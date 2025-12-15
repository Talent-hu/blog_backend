package model

type Pager struct {
	PageNo    int    `form:"pageNo" json:"pageNo" binding:"min=1"`             // 页码
	PageSize  int    `form:"pageSize" json:"pageSize" binding:"min=1,max=100"` // 每页条数
	SortBy    string `form:"sortBy" json:"sortBy" `                            // 排序字段
	SortOrder string `from:"sortOrder" json:"sortOrder" binding:"omitempty"`   // 排序方式
	Keyword   string `form:"keyword" json:"keyword"`                           // 关键字
}

func NewPager() *Pager {
	return &Pager{
		PageNo:    1,
		PageSize:  10,
		SortBy:    "created_at",
		SortOrder: "DESC",
	}
}

func (p *Pager) Default(pageNo, pageSize int) *Pager {
	if pageNo > 0 {
		p.PageNo = pageNo
	}
	if pageSize > 0 {
		p.PageSize = pageSize
	}
	return p
}

func (p *Pager) GetOffset() int {
	if p.PageNo < 1 {
		p.PageNo = 1
	}
	return (p.PageNo - 1) * p.PageSize
}

func (p *Pager) GetLimit() int {
	return p.PageSize
}

type PageResponse struct {
	Total int64 `json:"total"` // 总条数
	Data  any   `json:"data"`
}
