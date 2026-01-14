package databases

// ------------------------  用户/角色/权限--------------------------------//
type AccessRecord struct {
	ID           int    `gorm:"primary_key;unique_index"`     //平台唯一ID
	UserId       int    `gorm:"not null;index;default:0"`     //用户ID
	Ip           string `gorm:"not null;size:50;default:''"`  //登录IP
	HttpUrl      string `gorm:"not null;size:255;default:''"` //请求URL
	HttpMethod   string `gorm:"not null;size:10;default:''"`  //请求方法
	HttpReqBody  string `gorm:"not null;type:text"`           //请求体
	HttpRespBody string `gorm:"not null;type:text"`           //响应体
	Status       int    `gorm:"not null;index;default:0"`     //状态码
	Code         string `gorm:"not null;size:50;default:''"`  //响应代码
	Msg          string `gorm:"not null;type:text"`           //消息
	CostTime     int64  `gorm:"not null;default:0"`           //耗时 毫秒
	CreateTime   int64  `gorm:"not null;default:0"`           //创建时间
}

type adminAccessRecord struct {
	ID           int    `gorm:"primary_key;unique_index"`     //平台唯一ID
	UserId       int    `gorm:"not null;index;default:0"`     //用户ID
	Ip           string `gorm:"not null;size:50;default:''"`  //登录IP
	HttpUrl      string `gorm:"not null;size:255;default:''"` //请求URL
	HttpMethod   string `gorm:"not null;size:10;default:''"`  //请求方法
	HttpReqBody  string `gorm:"not null;type:text"`           //请求体
	HttpRespBody string `gorm:"not null;type:text"`           //响应体
	Status       int    `gorm:"not null;index;default:0"`     //状态码
	Code         string `gorm:"not null;size:50;default:''"`  //响应代码
	Msg          string `gorm:"not null;type:text"`           //消息
	CostTime     int64  `gorm:"not null;default:0"`           //耗时 毫秒
	CreateTime   int64  `gorm:"not null;default:0"`           //创建时间
}
