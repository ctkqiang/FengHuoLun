package model

type CSRCResponse struct {
	Code string       `json:"code"`
	Msg  string       `json:"msg"`
	Data ResponseData `json:"data"`
}

type ResponseData struct {
	Page           PageInfo    `json:"page"`
	PageList       []ListItem  `json:"pageList"`
	ObjType        string      `json:"objType"`
	ObjName        string      `json:"objName"`
	RealCardNumber string      `json:"realCardNumber"`
	Token          interface{} `json:"token"`
}

type PageInfo struct {
	Pages         int `json:"pages"`
	Count         int `json:"count"`
	PageSize      int `json:"pageSize"`
	PageNo        int `json:"pageNo"`
	PageFristItem int `json:"pageFristItem"`
	PageLastItem  int `json:"pageLastItem"`
}

type QueryParams struct {
	ObjName        string      `json:"obj_name"`
	RealCardnumber string      `json:"real_cardnumber"`
	Page           PageRequest `json:"page"`
}

type PageRequest struct {
	PageNo   int `json:"pageNo"`
	PageSize int `json:"pageSize"`
}

type ListItem struct {
	QryCreateTimeBegin           interface{} `json:"qry_create_time_begin"`
	QryCreateTimeEnd             interface{} `json:"qry_create_time_end"`
	QueryOrderBy                 interface{} `json:"query_order_by"`
	ObjHandID                    interface{} `json:"obj_hand_id"`
	ObjName                      string      `json:"obj_name"`
	CardType                     interface{} `json:"card_type"`
	CardNumber                   string      `json:"card_number"`
	PubDate                      string      `json:"pub_date"`
	DocTitle                     string      `json:"doc_title"`
	ObjPunishtype                interface{} `json:"obj_punishtype"`
	ObjPunishtypeID              interface{} `json:"obj_punishtype_id"`
	ObjType                      string      `json:"obj_type"`
	Flag                         interface{} `json:"flag"`
	RealCardnumber               interface{} `json:"real_cardnumber"`
	InfoType                     interface{} `json:"info_type"`
	PunishDept                   interface{} `json:"punish_dept"`
	Content                      interface{} `json:"content"`
	ObjCompany                   interface{} `json:"obj_company"`
	DeadDocID                    interface{} `json:"dead_doc_id"`
	RealPunishdept               interface{} `json:"real_punishdept"`
	LastModified                 interface{} `json:"last_modified"`
	Remark                       string      `json:"remark"`
	Importent                    interface{} `json:"importent"`
	ImportentDeadDate            interface{} `json:"importent_dead_date"`
	ID                           interface{} `json:"id"`
	DeadLine                     interface{} `json:"dead_line"`
	CrtTime                      interface{} `json:"crt_time"`
	ModTime                      interface{} `json:"mod_time"`
	PunsDealType                 interface{} `json:"puns_deal_type"`
	PunsDealSort                 interface{} `json:"puns_deal_sort"`
	PunsDealDecisionReportNumber interface{} `json:"puns_deal_decision_report_number"`
	CdType                       interface{} `json:"cd_type"`
	Page                         interface{} `json:"page"`
	IP                           interface{} `json:"ip"`
	Verification                 interface{} `json:"verification"`
	FlagList                     interface{} `json:"flagList"`
}

type ChinaSecuritiesRegulationCommisionResponse struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	CardNumber  string `json:"card_number"`
	PublishDate string `json:"publish_date"`
	RecordTitle string `json:"record_title"`
	Remark      string `json:"remark"`
}
