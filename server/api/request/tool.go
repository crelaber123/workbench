package request

type ToolJSONReq struct {
	Raw  string `json:"raw"`
	Mode string `json:"mode"`
}

type ToolTimestampReq struct {
	Raw  string `json:"raw"`
	Mode string `json:"mode"`
}

type ToolBase64Req struct {
	Raw  string `json:"raw"`
	Mode string `json:"mode"`
}
