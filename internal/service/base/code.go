package base

var Success = &ResultResp{Code: 0, Msg: "success"}
var Error = &ResultResp{Code: 50000, Msg: "系统错误"}
var Tip = &ResultResp{Code: 40000, Msg: "提示"}
