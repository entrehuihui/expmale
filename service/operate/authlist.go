package operate

import "gecaoji/service/myrpc/proto"

type AuthInfo struct {
	Name   string
	Authid string
}

// authlists ..
var authlists = []*proto.AthInfo{
	{
		Name:   "角色列表查看",
		Authid: "1",
	},
	{
		Name:   "角色创建",
		Authid: "2",
	},
	{
		Name:   "账号列表查看",
		Authid: "3",
	},
	{
		Name:   "账号创建",
		Authid: "4",
	},
	{
		Name:   "账号修改",
		Authid: "5",
	},
	{
		Name:   "产品列表查看",
		Authid: "6",
	},
	{
		Name:   "产品创建",
		Authid: "7",
	},
	{
		Name:   "产品修改",
		Authid: "8",
	},
	{
		Name:   "模块列表查看",
		Authid: "9",
	},
	{
		Name:   "模块创建",
		Authid: "10",
	},
	{
		Name:   "模块修改",
		Authid: "11",
	},
	{
		Name:   "用例列表查看",
		Authid: "12",
	},
	{
		Name:   "用例创建",
		Authid: "13",
	},
	{
		Name:   "用例修改",
		Authid: "14",
	},
	{
		Name:   "测试类型列表查看",
		Authid: "15",
	},
	{
		Name:   "测试类型创建",
		Authid: "16",
	},
	{
		Name:   "测试类型修改",
		Authid: "17",
	},
	{
		Name:   "项目查看",
		Authid: "18",
	},
	{
		Name:   "项目创建",
		Authid: "19",
	},
	{
		Name:   "项目修改",
		Authid: "20",
	},
	{
		Name:   "阶段查看",
		Authid: "21",
	},
	{
		Name:   "阶段创建",
		Authid: "22",
	},
	{
		Name:   "阶段修改",
		Authid: "23",
	},
	{
		Name:   "全部项目查看",
		Authid: "24",
	},
}

func GetAllAuthListsString() string {
	authString := ""
	for _, v := range authlists {
		authString += v.Authid + ","
	}
	if authString == "" {
		return authString
	}
	return authString[:len(authString)-1]
}

func GetAllAuthLists() []string {
	authList := make([]string, 0)
	for _, v := range authlists {
		authList = append(authList, v.Authid)
	}
	return authList
}
