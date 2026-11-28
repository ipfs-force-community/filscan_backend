package injector

import (
	"fmt"
	"github.com/google/wire"
	"gitlab.forceup.in/fil-data-factory/filscan-backend/modules/common/config"
	"gorm.io/driver/postgres"
	
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"
)

var GormProviderSet = wire.NewSet(NewGormDB)

// DefaultMaxOpenConns 是每个进程连接 PostgreSQL 的默认上限。
// 线上 PG max_connections=100，API 与 syncer 是两台进程各自建池：
// 旧的硬编码 500 会让两者合计远超服务端上限，连接耗尽时 syncer 的一致性检查
// 把「拿不到连接」误判为链分叉（详见 modules/syncer/syncer.go 的错误分类）。
// 40 × 2 = 80，给监控/巡检/临时 psql 留出余量；可由 config.db_max_open_conns 覆盖。
const DefaultMaxOpenConns = 40

// resolveMaxOpenConns 返回本进程应使用的 PG 连接池上限。
// 配置缺省或非正数时一律回落到安全默认值，绝不返回 0（database/sql 的 0 表示无上限）。
func resolveMaxOpenConns(conf *config.Config) int {
	if conf == nil || conf.DBMaxOpenConns == nil || *conf.DBMaxOpenConns <= 0 {
		return DefaultMaxOpenConns
	}
	return *conf.DBMaxOpenConns
}

func NewGormDB(conf *config.Config) (*gorm.DB, func(), error) {
	
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             5 * time.Second, // Slow SQL threshold
			LogLevel:                  logger.Error,    // Log level
			IgnoreRecordNotFoundError: true,            // Ignore ErrRecordNotFound error for logger
			Colorful:                  true,            // Disable color
		},
	)
	
	db, err := newGormDB(*conf.DSN, &gorm.Config{
		Logger:                   newLogger,
		DisableNestedTransaction: true,
	})
	if err != nil {
		return nil, nil, err
	}
	_db, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	
	_db.SetMaxOpenConns(resolveMaxOpenConns(conf))
	_db.SetConnMaxIdleTime(30 * time.Second)
	
	return db, func() {
		d, _ := db.DB()
		if d != nil {
			_ = d.Close()
		}
	}, nil
}

func newGormDB(dsn string, opts ...gorm.Option) (*gorm.DB, error) {
	_opts := make([]gorm.Option, 0)
	if len(opts) == 0 {
		_opts = append(_opts, &gorm.Config{
			Logger: logger.Default,
		})
	} else {
		_opts = append(_opts, opts...)
	}
	db, err := gorm.Open(postgres.Open(dsn), _opts...)
	if err != nil {
		err = fmt.Errorf("connect postgres error: %s", err)
		return nil, err
	}
	_db, err := db.DB()
	if err != nil {
		err = fmt.Errorf("get postgres sql.DB error: %s", err)
		return nil, err
	}
	err = _db.Ping()
	if err != nil {
		err = fmt.Errorf("ping postgres error:%s", err)
		return nil, err
	}
	return db, nil
}
