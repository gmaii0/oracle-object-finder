package oracle

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"regexp"
	"strings"

	_ "github.com/godror/godror" 
)

type ConnCfg interface {
	GetName() string
	GetHost() string
	GetPort() int
	GetService() string
	GetPassEnv() string
}

// адаптер под config.ConnCfg
type Conn struct {
	Name    string
	Host    string
	Port    int
	Service string
	PassEnv string
}

func (c Conn) GetName() string    { return c.Name }
func (c Conn) GetHost() string    { return c.Host }
func (c Conn) GetPort() int       { return c.Port }
func (c Conn) GetService() string { return c.Service }
func (c Conn) GetPassEnv() string { return c.PassEnv }

var rePwd = regexp.MustCompile(`password="[^"]*"`)

func maskDSN(dsn string) string { return rePwd.ReplaceAllString(dsn, `password="******"`) }

// godror DSN (key=value) + sysdba=1
func BuildDSN(c ConnCfg) (string, error) {
	if c.GetService() == "" || strings.EqualFold(c.GetService(), "REPLACE_ME") {
		return "", fmt.Errorf("[%s] не задан ServiceName (host=%s)", c.GetName(), c.GetHost())
	}
	pass := os.Getenv(c.GetPassEnv())
	if pass == "" {
		return "", fmt.Errorf("[%s] переменная %s не установлена", c.GetName(), c.GetPassEnv())
	}
	return fmt.Sprintf(`user="sys" password="%s" connectString="%s:%d/%s" sysdba=1`,
		pass, c.GetHost(), c.GetPort(), c.GetService()), nil
}

// поиск по одной БД
func SearchOne(ctx context.Context, c ConnCfg, sqlText string, scanMode int, label string, pattern string) ([]Row, error) {
	dsn, err := BuildDSN(c)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("godror", dsn)
	if err != nil {
		return nil, fmt.Errorf("[%s] sql.Open: %v", c.GetName(), err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("[%s] Ping %s: %v", c.GetName(), maskDSN(dsn), err)
	}

	rows, err := db.QueryContext(ctx, sqlText, pattern)
	if err != nil {
		return nil, fmt.Errorf("[%s] query: %v", c.GetName(), err)
	}
	defer rows.Close()

	out := make([]Row, 0, 64)
	switch scanMode {
	case 1:
		var username string
		for rows.Next() {
			if err := rows.Scan(&username); err != nil {
				return nil, fmt.Errorf("[%s] scan: %v", c.GetName(), err)
			}
			out = append(out, Row{DB: c.GetName(), Type: label, Name: username})
		}
	case 2:
		var name, owner string
		for rows.Next() {
			if err := rows.Scan(&name, &owner); err != nil {
				return nil, fmt.Errorf("[%s] scan: %v", c.GetName(), err)
			}
			out = append(out, Row{DB: c.GetName(), Type: label, Name: name, Owner: owner})
		}
	case 3:
		var name, owner, otype string
		for rows.Next() {
			if err := rows.Scan(&name, &owner, &otype); err != nil {
				return nil, fmt.Errorf("[%s] scan: %v", c.GetName(), err)
			}
			out = append(out, Row{DB: c.GetName(), Type: otype, Name: name, Owner: owner})
		}
	case 4:
		var dbLink, host, user string
		for rows.Next() {
			if err := rows.Scan(&dbLink, &host, &user); err != nil {
				return nil, fmt.Errorf("[%s] scan: %v", c.GetName(), err)
			}
			out = append(out, Row{
				DB:    c.GetName(),
				Type:  label,  // "DB_LINK"
				Name:  dbLink, // имя dblink
				Owner: user,   // чтобы не ломать общую таблицу
				Host:  host,
				User:  user,
			})
		}
	default:
		return nil, fmt.Errorf("[%s] неверный scanMode", c.GetName())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[%s] rows.Err: %v", c.GetName(), err)
	}
	return out, nil
}
