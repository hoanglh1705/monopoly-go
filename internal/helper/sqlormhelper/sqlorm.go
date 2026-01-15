package sqlormhelper

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type (
	SqlGormDatabase interface {
		Open() *gorm.DB
		Close() error
		Begin() *gorm.DB
		Commit(tx *gorm.DB) *gorm.DB
		Rollback(tx *gorm.DB) *gorm.DB
		GetConn() (*gorm.DB, error)
		List(ctx context.Context, input *ListInput) *gorm.DB
	}

	GormConnectionOptions struct {
		Dsn        string
		GormConfig *gorm.Config
	}

	// IdBaseEntity
	IdBaseEntity struct {
		Id               string         `gorm:"primaryKey"`
		CreatedTs        int64          `gorm:"column:created_ts;autoCreateTime:milli"`
		CreatedUser      string         `gorm:"column:created_user"`
		LastModifiedTs   int64          `gorm:"column:last_modified_ts;autoUpdateTime:milli"`
		LastModifiedUser string         `gorm:"column:last_modified_user"`
		DeletedAt        gorm.DeletedAt `gorm:"index"`
	}

	// UuidBaseEntity
	BaseEntity struct {
		CreatedTime      time.Time      `gorm:"column:created_time;type:timestamptz;autoCreateTime"`
		CreatedUser      string         `gorm:"column:created_user;type:text"`
		LastModifiedTime time.Time      `gorm:"column:last_modified_time;type:timestamptz;autoUpdateTime"`
		LastModifiedUser string         `gorm:"column:last_modified_user;type:text"`
		DeletedAt        gorm.DeletedAt `gorm:"index"`
	}

	BaseEntityTs struct {
		CreatedTs        int64          `gorm:"column:created_ts;autoCreateTime:milli"`
		CreatedUser      string         `gorm:"column:created_user"`
		LastModifiedTs   int64          `gorm:"column:last_modified_ts;autoUpdateTime:milli"`
		LastModifiedUser string         `gorm:"column:last_modified_user"`
		DeletedAt        gorm.DeletedAt `gorm:"index"`
	}

	BaseEntityWithId struct {
		Id               string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"` // url - go-querystring
		CreatedTs        int64          `gorm:"column:created_ts;autoCreateTime:milli"`
		CreatedUser      string         `gorm:"column:created_user"`
		LastModifiedTs   int64          `gorm:"column:last_modified_ts;autoUpdateTime:milli"`
		LastModifiedUser string         `gorm:"column:last_modified_user"`
		DeletedAt        gorm.DeletedAt `gorm:"index"`
	}

	ListInput struct {
		Model         interface{}
		Target        interface{}
		Limit         int
		Descending    bool
		OrderByColumn string
		LastQueryId   string
		WhereClauses  [][]string
	}

	GetByIdInput struct {
		Model         interface{}
		Target        interface{}
		Id            string
		Descending    bool
		OrderByColumn string
		LastQueryId   string
		WhereClauses  [][]string
	}

	ConditionExpression struct {
		Column   string
		Value    string
		Operator string
	}
)

const (
	ExpressionOperator_Eq  = "Eq"
	ExpressionOperator_Gt  = "Gt"
	ExpressionOperator_Lt  = "Lt"
	ExpressionOperator_Gte = "Gte"
	ExpressionOperator_Lte = "Lte"
)
