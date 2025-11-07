package types

var Success = BaseResp{Code: 0, Msg: "success"}
var Error = BaseResp{Code: 50000, Msg: "系统错误"}
var Tip = BaseResp{Code: 40000, Msg: "提示"}
