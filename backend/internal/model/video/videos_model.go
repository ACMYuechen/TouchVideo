// Code scaffolded by goctl. Only init once, Safe to edit.
// gorm

package video

import "gorm.io/gorm"

var _ VideosModel = (*customVideosModel)(nil)

type (
	// VideosModel 原生 DB 接口，不走缓存
	VideosModel interface {
		videosModel
	}

	customVideosModel struct {
		*defaultVideosModel
	}
)

// NewVideosModel 创建纯 DB model
func NewVideosModel(conn *gorm.DB) VideosModel {
	return &customVideosModel{
		defaultVideosModel: newVideosModel(conn),
	}
}
