package sqlormhelper

import (
	"context"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type gormPostgresqlDB struct {
	db *gorm.DB
}

func NewGormPostgresqlDB(options *GormConnectionOptions) SqlGormDatabase {
	pretreatmentConfig(true)
	db, err := initGormPostgresqlDB(options)
	if err != nil {
		panic(err)
	}
	return &gormPostgresqlDB{
		db: db,
	}
}

func (h gormPostgresqlDB) Open() *gorm.DB {
	return h.db
}

func (h *gormPostgresqlDB) Close() error {
	return nil
}

func (h gormPostgresqlDB) Begin() *gorm.DB {
	return h.db.Begin()
}

func (h gormPostgresqlDB) Commit(tx *gorm.DB) *gorm.DB {
	return tx.Commit()
}

func (h gormPostgresqlDB) Rollback(tx *gorm.DB) *gorm.DB {
	return tx.Rollback()
}

func (h gormPostgresqlDB) GetConn() (*gorm.DB, error) {
	return h.db, nil
}

func (h gormPostgresqlDB) CreateConditions(ctx context.Context, expressions []*ConditionExpression) []any {
	conds := []any{}

	if len(expressions) > 0 {
		for _, exp := range expressions {
			switch exp.Operator {
			case "Eq":
				conds = append(conds, clause.Eq{
					Column: exp.Column,
					Value:  exp.Value,
				})
			case "Gt":
				conds = append(conds, clause.Gt{
					Column: exp.Column,
					Value:  exp.Value,
				})
			case "Lt":
				conds = append(conds, clause.Lt{
					Column: exp.Column,
					Value:  exp.Value,
				})
			case "Gte":
				conds = append(conds, clause.Gte{
					Column: exp.Column,
					Value:  exp.Value,
				})
			case "Lte":
				conds = append(conds, clause.Lte{
					Column: exp.Column,
					Value:  exp.Value,
				})
			}
		}
	}

	return conds
}

func (h gormPostgresqlDB) List(ctx context.Context, input *ListInput) *gorm.DB {
	db := h.Open()
	result := db.Model(input.Model)

	if input.LastQueryId != "" {
		if input.Descending {
			result.Where("id < ?", input.LastQueryId)
		} else {
			result.Where("id > ?", input.LastQueryId)
		}
	}
	if len(input.WhereClauses) > 0 {
		for _, clause := range input.WhereClauses {
			result.Where(clause)
		}
	}
	if input.Descending {
		if input.OrderByColumn != "" {
			result.Order(clause.OrderByColumn{Column: clause.Column{Name: input.OrderByColumn}, Desc: true})
		} else {
			result.Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true})
		}
	}
	if input.Limit > 0 {
		result.Limit(input.Limit)
	}
	return result.Find(input.Target)
}

func initGormPostgresqlDB(options *GormConnectionOptions) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(options.Dsn), options.GormConfig)
	if err != nil {
		panic(err)
	}

	return db, nil
}

func pretreatmentConfig(enableLog bool) {
	config := new(gorm.Config)

	namingStrategy := schema.NamingStrategy{
		SingularTable: true, // use singular table name, table for `User` would be `user` with this option enabled
	}

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             time.Second, // Slow SQL threshold
			LogLevel:                  logger.Info, // Log level
			IgnoreRecordNotFoundError: true,        // Ignore ErrRecordNotFound error for logger
			Colorful:                  true,        // Disable color
		},
	)

	if enableLog {
		config.Logger = newLogger
	}

	config.NamingStrategy = namingStrategy
	config.PrepareStmt = true
}
