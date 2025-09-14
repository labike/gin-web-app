package models

// 定义请求参数结构体

type ParamSignUp struct {
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
	RePassword string `json:"re_password" binding:"required,eqfield=Password"`
}

type ParamLogin struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type VoteData struct {
	// UserID
	PostID    string `json:"post_id" binding:"required"`              // 帖子id
	Direction int8   `json:"direction,string" binding:"oneof=1 0 -1"` // 赞成1 反对-1 取消0
}

type ParamPostList struct {
	CommunityID int64  `json:"community_id" form:"community_id"`
	PageNo      int64  `json:"pageNo" form:"pageNo"`
	PageSize    int64  `json:"pageSize" form:"pageSize"`
	Order       string `json:"order" form:"order"`
}

const (
	OrderTime  = "time"
	OrderScore = "score"
)
