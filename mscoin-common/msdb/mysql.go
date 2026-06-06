package msdb

import (
	"fmt"
	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/jmoiron/sqlx/reflectx"
	"strings"
	"sync"
	"unicode"
)

var mapperOnce sync.Once

func OpenMySQL(dataSource string) *MsDB {
	db, err := sqlx.Open("mysql", dataSource)
	if err != nil {
		panic("连接数据库失败, error=" + err.Error())
	}
	mapperOnce.Do(func() {
		sqlx.NameMapper = toSnake
	})
	db.Mapper = reflectx.NewMapperTagFunc("gorm", toSnake, parseGormColumn)
	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(10)
	if err := db.Ping(); err != nil {
		panic("连接数据库失败, error=" + err.Error())
	}
	return &MsDB{
		Conn: db,
	}
}

func MysqlConfigDSN(cfg mysql.Config) string {
	return cfg.FormatDSN()
}

func parseGormColumn(tag string) string {
	parts := strings.Split(tag, ";")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "column:") {
			return strings.TrimPrefix(part, "column:")
		}
	}
	return tag
}

func toSnake(value string) string {
	var builder strings.Builder
	builder.Grow(len(value) + 4)
	for i, r := range value {
		if unicode.IsUpper(r) {
			if i > 0 {
				builder.WriteByte('_')
			}
			builder.WriteRune(unicode.ToLower(r))
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

func mustStruct(value any) any {
	if value == nil {
		panic("msdb: nil struct")
	}
	return value
}

func UnsupportedSaveValue(table string) error {
	return fmt.Errorf("msdb: unsupported save value for table %s", table)
}
