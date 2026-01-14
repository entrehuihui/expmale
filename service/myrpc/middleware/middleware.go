package middleware

import (
	"context"
	"fmt"
	"gecaoji/service/public/tools"
	"log"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/auth"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// MyAuthFunction .
func MyAuthFunction(ctx context.Context) (context.Context, error) {
	token, err := auth.AuthFromMD(ctx, "Bearer")
	if err != nil {
		return nil, status.Errorf(301, "登录已过期1 %s", err.Error())
	}
	if token == "" {
		return nil, status.Errorf(301, "登录已过期2 token为空")
	}

	tokenData, err := tools.ParseJWT(token)
	if err != nil {
		return nil, status.Errorf(301, "登录已过期2 %s", err.Error())
	}

	// 使用context.WithValue添加了值后，可以用Value(key)方法获取值
	newCtx := tools.SetTokenValue(ctx, tokenData)
	return newCtx, nil
}

// ------------- 选择器 --------------//
// 返回true表示使用该拦截器，false表示跳过该拦截器
func AllButHealthZ(ctx context.Context, callMeta interceptors.CallMeta) bool {
	// log.Println("callMeta.Method===>>", callMeta.Method)
	// log.Println("callMeta.Service===>>", callMeta.Service)
	// log.Println("callMeta.Typ===>>", callMeta.Typ)
	// log.Println("callMeta.IsClient===>>", callMeta.IsClient)
	// if callMeta.Service == "proto.Role" {
	// 	if callMeta.Method == "GetRole" {
	// 		return false
	// 	}
	// }
	return healthpb.Health_ServiceDesc.ServiceName != callMeta.Service
}

// ------------- 选择器 --------------//

func InterceptorLogger() logging.Logger {
	return logging.LoggerFunc(func(ctx context.Context, lvl logging.Level, msg string, fields ...any) {
		switch lvl {
		case logging.LevelDebug:
			msg = fmt.Sprintf("DEBUG :%v", msg)
		case logging.LevelInfo:
			msg = fmt.Sprintf("INFO :%v", msg)
		case logging.LevelWarn:
			msg = fmt.Sprintf("WARN :%v", msg)
		case logging.LevelError:
			msg = fmt.Sprintf("ERROR :%v", msg)
		default:
			panic(fmt.Sprintf("unknown level %v", lvl))
		}

		md, _ := metadata.FromIncomingContext(ctx)
		fields = append([]any{"msg", msg, "realAddress", md["x-forwarded-for"]}, fields...)
		log.Println(fields)
	})
}

func AllButHealthZfunc(ctx context.Context, callMeta interceptors.CallMeta) bool {
	return healthpb.Health_ServiceDesc.ServiceName != callMeta.Service
}
func CustomFunc(p any) (err error) {
	return status.Errorf(codes.Unknown, "panic triggered: ====>> %v", p)
}

// ----------- 限流器---------------//
type AlwaysPassLimiter struct{}

func (*AlwaysPassLimiter) Limit(_ context.Context) error {
	// Example rate limiter could be implemented using e.g. github.com/juju/ratelimit
	//	// Take one token per request. This call doesn't block.
	//	tokenRes := l.tokenBucket.TakeAvailable(1)
	//
	//	// When rate limit reached, return specific error for the clients.
	//	if tokenRes == 0 {
	//		return fmt.Errorf("APP-XXX: reached Rate-Limiting %d", l.tokenBucket.Available())
	//	}
	//
	//	// Rate limit isn't reached.
	//	return nil
	// }
	return nil
}
