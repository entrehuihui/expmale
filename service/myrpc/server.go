package myrpc

import (
	"context"
	"crypto/tls"
	"gecaoji/service/myrpc/middleware"
	"gecaoji/service/myrpc/proto"
	"gecaoji/service/myrpc/service"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"strings"

	grpcprom "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/auth"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/ratelimit"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/selector"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/metadata"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/spf13/viper"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/net/http2"
	"golang.org/x/time/rate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

type config struct {
	CertPemPath string
	CertKeyPath string
	grpcPort    string
	serverName  string
}

func loadConfig() config {
	return config{
		CertPemPath: viper.GetString("Certs.serverDir") + "server.pem",
		CertKeyPath: viper.GetString("Certs.serverDir") + "server.key",
		grpcPort:    ":" + strconv.Itoa(viper.GetInt("Server.port")),
		serverName:  viper.GetString("Server.serviceAddr"),
	}
}

// GetTLSConfig .
func GetTLSConfig(certPemPath, certKeyPath string) *tls.Config {
	var certKeyPair *tls.Certificate
	cert, err := os.ReadFile(certPemPath)
	if err != nil {
		log.Fatal(err)
	}
	key, err := os.ReadFile(certKeyPath)
	if err != nil {
		log.Fatal(err)
	}

	pair, err := tls.X509KeyPair(cert, key)
	if err != nil {
		log.Println("TLS KeyPair err: ", err)
	}
	certKeyPair = &pair

	return &tls.Config{
		Certificates: []tls.Certificate{*certKeyPair},
		NextProtos:   []string{http2.NextProtoTLS},
		ServerName:   viper.GetString("Server.serverName"),
	}
}

// StartServer 启动GRPC相关服务
func StartServer() {
	cfg := loadConfig()

	tlsConfig := GetTLSConfig(cfg.CertPemPath, cfg.CertKeyPath)
	grpcServer := startGRPC(cfg, tlsConfig)
	gwServer := startGW(cfg)

	conn, err := net.Listen("tcp", cfg.grpcPort)
	if err != nil {
		log.Fatal(err)
	}
	srv := http.Server{
		Addr:      cfg.grpcPort,
		Handler:   GrpcHandlerFunc(grpcServer, gwServer),
		TLSConfig: tlsConfig,
	}
	srv.Serve(tls.NewListener(conn, tlsConfig))
}

// GrpcHandlerFunc ..
func GrpcHandlerFunc(grpcServer *grpc.Server, otherHandler http.Handler) http.Handler {
	if otherHandler == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			grpcServer.ServeHTTP(w, r)
		})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor == 2 && strings.Contains(r.Header.Get("Content-Type"), "application/grpc") {
			grpcServer.ServeHTTP(w, r)
		} else {
			allowCORS(otherHandler).ServeHTTP(w, r)
		}
	})
}

func preflightHandler(w http.ResponseWriter, r *http.Request) {
	// 跨域设置
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,PUT,PATCH,POST,DELETE")
	w.Header().Set("Access-Control-Allow-Headers", "Origin,X-Requested-With,Content-Type,Accept,Authorization")
}
func allowCORS(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			if r.Method == "OPTIONS" && r.Header.Get("Access-Control-Request-Method") != "" {
				preflightHandler(w, r)
				return
			}
		}
		h.ServeHTTP(w, r)
	})
}

func startGRPC(cfg config, tlsConfig *tls.Config) *grpc.Server {
	creds, err := credentials.NewServerTLSFromFile(cfg.CertPemPath, cfg.CertKeyPath)
	if err != nil {
		panic(err)
	}

	reg := prometheus.NewRegistry()
	// ------------- 中间件srvMetrics --------------//
	srvMetrics := grpcprom.NewServerMetrics(
		grpcprom.WithServerHandlingTimeHistogram(
			grpcprom.WithHistogramBuckets([]float64{0.001, 0.01, 0.1, 0.3, 0.6, 1, 3, 6, 9, 20, 30, 60, 90, 120}),
		),
		// Add tenant_name as a context label. This server option is necessary
		// to initialize the metrics with the labels that will be provided
		// dynamically from the context. This should be used in tandem with
		// WithLabelsFromContext in the interceptor options.
		grpcprom.WithContextLabels(viper.GetString("Server.name")),
	)
	reg.MustRegister(srvMetrics)
	exemplarFromContext := func(ctx context.Context) prometheus.Labels {
		if span := trace.SpanContextFromContext(ctx); span.IsSampled() {
			return prometheus.Labels{"traceID": span.TraceID().String()}
		}
		return nil
	}
	labelsFromContext := func(ctx context.Context) prometheus.Labels {
		labels := prometheus.Labels{}
		md := metadata.ExtractIncoming(ctx)
		tenantName := md.Get("tenant-name")
		if tenantName == "" {
			tenantName = "unknown"
		}
		labels["tenant_name"] = tenantName

		return labels
	}
	// ------------- 中间件srvMetrics --------------//
	// ------------- 日志 --------------//
	component := viper.GetString("Server.name")
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{}))
	rpcLogger := logger.With("service", "gRPC/server", "component", component)
	logTraceID := func(ctx context.Context) logging.Fields {
		if span := trace.SpanContextFromContext(ctx); span.IsSampled() {
			return logging.Fields{"traceID", span.TraceID().String()}
		}
		return nil
	}
	// ------------- 日志 --------------//
	// ------------- Panic恢复 --------------//
	panicsTotal := promauto.With(reg).NewCounter(prometheus.CounterOpts{
		Name: "grpc_req_panics_recovered_total",
		Help: "Total number of gRPC requests recovered from internal panic.",
	})
	grpcPanicRecoveryHandler := func(p any) (err error) {
		panicsTotal.Inc()
		rpcLogger.Error("recovered from panic", "panic", p, "stack", debug.Stack())
		return status.Errorf(codes.Internal, "%s", p)
	}
	// ------------- Panic恢复 --------------//
	// ------------ 限流器 --------------//
	realLimiter := &middleware.AlwaysPassLimiter{}
	// ------------ 限流器 --------------//

	server := service.NewService()
	gs := grpc.NewServer(
		grpc.Creds(creds),
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			srvMetrics.UnaryServerInterceptor(
				grpcprom.WithExemplarFromContext(exemplarFromContext),
				grpcprom.WithLabelsFromContext(labelsFromContext),
			),
			ratelimit.UnaryServerInterceptor(realLimiter),
			logging.UnaryServerInterceptor(interceptorLogger(rpcLogger), logging.WithFieldsFromContext(logTraceID)),
			selector.UnaryServerInterceptor(auth.UnaryServerInterceptor(middleware.MyAuthFunction), selector.MatchFunc(middleware.AllButHealthZ)),
			recovery.UnaryServerInterceptor(recovery.WithRecoveryHandler(grpcPanicRecoveryHandler)),
		),
		grpc.ChainStreamInterceptor(
			srvMetrics.StreamServerInterceptor(
				grpcprom.WithExemplarFromContext(exemplarFromContext),
				grpcprom.WithLabelsFromContext(labelsFromContext),
			),
			ratelimit.StreamServerInterceptor(realLimiter),
			logging.StreamServerInterceptor(interceptorLogger(rpcLogger), logging.WithFieldsFromContext(logTraceID)),
			selector.StreamServerInterceptor(auth.StreamServerInterceptor(middleware.MyAuthFunction), selector.MatchFunc(middleware.AllButHealthZ)),
			recovery.StreamServerInterceptor(recovery.WithRecoveryHandler(grpcPanicRecoveryHandler)),
		),
	)

	// 注入GRPC服务
	proto.RegisterRoleServer(gs, server)
	proto.RegisterUserServer(gs, server)
	// 注入GRPC服务

	log.Println("准备启动GRPC服务", cfg.grpcPort)
	return gs
}

type tokenBucketLimiter struct {
	limiter *rate.Limiter
}

func interceptorLogger(l *slog.Logger) logging.Logger {
	return logging.LoggerFunc(func(ctx context.Context, lvl logging.Level, msg string, fields ...any) {
		l.Log(ctx, slog.Level(lvl), msg, fields...)
	})
}

func startGW(cfg config) *http.ServeMux {
	ctx := context.Background()
	dcreds, err := credentials.NewClientTLSFromFile(cfg.CertPemPath, cfg.serverName)
	if err != nil {
		log.Fatal(err)
	}

	mux := runtime.NewServeMux()

	opts := []grpc.DialOption{grpc.WithTransportCredentials(dcreds)}

	// 注入GW服务
	err = proto.RegisterRoleHandlerFromEndpoint(ctx, mux, cfg.grpcPort, opts)
	if err != nil {
		log.Fatal("启动GW错误:", err)
	}
	err = proto.RegisterUserHandlerFromEndpoint(ctx, mux, cfg.grpcPort, opts)
	if err != nil {
		log.Fatal("启动GW错误:", err)
	}
	// 注入GW服务

	gwmux := http.NewServeMux()
	gwmux.Handle("/"+viper.GetString("Server.port")+"/metrics", promhttp.Handler())
	gwmux.Handle("/"+viper.GetString("Server.port")+"/", mux)
	gwmux.Handle("/", http.FileServer(http.Dir("./dist")))
	serveSwagger(gwmux)

	return gwmux
}

// swagger UI
func serveSwagger(mux *http.ServeMux) {
	mux.HandleFunc("/swagger.json", func(w http.ResponseWriter, req *http.Request) {
		io.Copy(w, strings.NewReader(proto.AiasJSON))
	})
	prefix := "/swagger/"
	mux.Handle(prefix, http.StripPrefix(prefix, http.FileServer(http.Dir("./swagger"))))
}
