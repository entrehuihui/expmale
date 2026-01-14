package databases

import (
	"log"
	"time"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 连接DB
var db *gorm.DB

// GetDB 获取DB
func GetDB() *gorm.DB {
	return db
}

// InitMysql 初始化mysql连接
func InitMysql() (err error) {
	user := viper.GetString("Mysql.user")
	password := viper.GetString("Mysql.password")
	host := viper.GetString("Mysql.host")
	dbname := viper.GetString("Mysql.dbname")

	dsn := user + ":" + password + "@tcp(" + host + ")/" + dbname + "?charset=utf8&parseTime=True&loc=Local"
loop:
	// 循环重连数据库
	log.Println("循环重连数据库")
	Config := gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	}

	if viper.GetBool("Mysql.info") {
		Config.Logger = logger.Default.LogMode(logger.Info)
	}

	db, err = gorm.Open(mysql.Open(dsn), &Config)
	if err != nil {
		log.Println("mysql db isn't connect error :", err)
		time.Sleep(3 * time.Second)
		goto loop
	}
	// 开启打印日志
	// db.LogMode(true)

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	// SetMaxIdleConns 设置空闲连接池中连接的最大数量
	sqlDB.SetMaxIdleConns(10)
	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(100)
	// SetConnMaxLifetime 设置了连接可复用的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 迁移数据表
	err = db.AutoMigrate(AccessRecord{})
	if err != nil {
		log.Fatal(err)
	}
	// autoIncrement()
	// createAdmin()
	return
}

// 设置自增起始值
func autoIncrement() {
	// ALTER TABLE yourTableName AUTO_INCREMENT = 1000;
	// err := GetDB().Exec("ALTER TABLE orderlists AUTO_INCREMENT = 10000;").Error
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// err = GetDB().Exec("ALTER TABLE configlists AUTO_INCREMENT = 10000;").Error
	// if err != nil {
	// 	log.Fatal(err)
	// }
}

// // 创建超级账号
// func createAdmin() {
// 	// 查询是否有超级账号
// 	userInfo := new(Userlist)
// 	err := GetDB().Where("id = 1").First(userInfo).Error
// 	if err != nil {
// 		if err != gorm.ErrRecordNotFound {
// 			log.Fatal("查询超级账号错误")
// 		}
// 		// 没有超级账号 则创建
// 		err = GetDB().Create(&Userlist{
// 			ID:         1,
// 			Userid:     1,
// 			Username:   "admin@orbbec.com",
// 			Createtime: tools.GetTimes(),
// 			Updatetime: tools.GetTimes(),
// 			Del:        0,
// 			Name:       "admin@orbbec.com",
// 			Password:   tools.MD5("Admin1"),
// 			Roleid:     -99,
// 			Rolename:   "超级账号",
// 			Details:    "超级账号",
// 			State:      1,
// 		}).Error
// 		if err != nil {
// 			log.Fatal("创建超级账号错误", err.Error())
// 		}
// 		log.Println("超级账号创建成功. 账号:admin@orbbec.com  密码:Admin1")
// 		return
// 	}
// }
