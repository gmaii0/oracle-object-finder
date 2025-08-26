package web

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"oracle-object-finder/internal/config"
	"oracle-object-finder/internal/export"
	"oracle-object-finder/internal/oracle"
)

type envRow struct {
	DB  string
	Key string
	Ok  bool
}
type pingRow struct {
	DB  string
	Ok  bool
	Err string
}
type DiagData struct {
	EnvRows  []envRow
	PingRows []pingRow
}

type PageData struct {
	Conns         []config.ConnCfg
	SelectedConns map[string]bool
	ObjectType    string
	Pattern       string
	Results       []oracle.Row
	Errors        []string
	Took          time.Duration
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Conns:         config.Conns,
		SelectedConns: map[string]bool{},
		ObjectType:    "0",
		Pattern:       "%",
	}

	switch r.Method {
	case http.MethodGet:
		_ = tpl.Execute(w, data)
		return

	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			data.Errors = append(data.Errors, "Ошибка формы")
			_ = tpl.Execute(w, data)
			return
		}
		data.ObjectType = r.FormValue("type")
		p := strings.ToUpper(strings.TrimSpace(r.FormValue("pattern")))
		if p == "" {
			p = "%"
		}
		data.Pattern = p

		selected := r.Form["conn"]
		selMap := map[string]bool{}
		for _, s := range selected {
			selMap[s] = true
		}
		data.SelectedConns = selMap

		sqlText, scanMode, label := oracle.BuildQuery(data.ObjectType)
		if sqlText == "" {
			data.Errors = append(data.Errors, "Неверный тип объекта")
			_ = tpl.Execute(w, data)
			return
		}

		targets := filterTargets(selMap)
		start := time.Now()
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()

		var wg sync.WaitGroup
		mu := &sync.Mutex{}
		res := make([]oracle.Row, 0, 256)
		errs := make([]string, 0, 8)

		for _, c := range targets {
			cc := c
			wg.Add(1)
			go func() {
				defer wg.Done()
				rows, err := oracle.SearchOne(ctx, adapt(cc), sqlText, scanMode, label, data.Pattern)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					errs = append(errs, err.Error())
					return
				}
				res = append(res, rows...)
			}()
		}
		wg.Wait()
		data.Took = time.Since(start)

		sortResults(res)
		data.Results = res
		data.Errors = errs

		_ = tpl.Execute(w, data)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func ExportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Ошибка формы", http.StatusBadRequest)
		return
	}
	objectType := r.FormValue("type")
	pattern := strings.ToUpper(strings.TrimSpace(r.FormValue("pattern")))
	if pattern == "" {
		pattern = "%"
	}

	selMap := map[string]bool{}
	for _, s := range r.Form["conn"] {
		selMap[s] = true
	}
	sqlText, scanMode, label := oracle.BuildQuery(objectType)
	if sqlText == "" {
		http.Error(w, "Неверный тип объекта", http.StatusBadRequest)
		return
	}

	targets := filterTargets(selMap)
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		res  = make([]oracle.Row, 0, 256)
		errs = make([]string, 0, 8)
	)
	for _, c := range targets {
		cc := c
		wg.Add(1)
		go func() {
			defer wg.Done()
			rows, err := oracle.SearchOne(ctx, adapt(cc), sqlText, scanMode, label, pattern)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err.Error())
				return
			}
			res = append(res, rows...)
		}()
	}
	wg.Wait()

	sortResults(res)

	meta := export.Meta{
		ObjectType: objectType,
		Pattern:    pattern,
		Targets:    names(targets),
		Errors:     errs,
	}
	if err := export.WriteXLSX(w, res, meta); err != nil {
		http.Error(w, fmt.Sprintf("Ошибка формирования Excel: %v", err), http.StatusInternalServerError)
		return
	}
}

// helpers

func filterTargets(sel map[string]bool) []config.ConnCfg {
	if len(sel) == 0 {
		return config.Conns
	}
	out := make([]config.ConnCfg, 0, len(sel))
	for _, c := range config.Conns {
		if sel[c.Name] {
			out = append(out, c)
		}
	}
	return out
}

func sortResults(res []oracle.Row) {
	sort.Slice(res, func(i, j int) bool {
		if res[i].DB != res[j].DB {
			return res[i].DB < res[j].DB
		}
		if res[i].Type != res[j].Type {
			return res[i].Type < res[j].Type
		}
		if res[i].Owner != res[j].Owner {
			return res[i].Owner < res[j].Owner
		}
		return res[i].Name < res[j].Name
	})
}

func names(cs []config.ConnCfg) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.Name)
	}
	return out
}

// адаптер для oracle.ConnCfg интерфейса
func adapt(c config.ConnCfg) oracle.Conn {
	return oracle.Conn{
		Name:    c.Name,
		Host:    c.Host,
		Port:    c.Port,
		Service: c.Service,
		PassEnv: c.PassEnv,
	}
}
