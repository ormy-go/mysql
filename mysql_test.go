package mysql

import (
	"bytes"
	"testing"

	"github.com/go-sql-driver/mysql"

	"github.com/ormy-go/ormy/clause"
)

func TestNew(t *testing.T) {
	dialector := New(Config{DSN: "gorm:gorm@tcp(127.0.0.1:9910)/gorm?charset=utf8&parseTime=True&loc=Local"})
	d, ok := dialector.(*Dialector)
	if !ok {
		t.Fatal("dialector is not *Dialector")
	}
	if d.DSNConfig == nil {
		t.Error("dialector.DSNConfig is nil")
	}

	dialector = New(Config{DSNConfig: mysql.NewConfig()})
	d, ok = dialector.(*Dialector)
	if !ok {
		t.Fatal("dialector is not *Dialector")
	}
	if d.DSN == "" {
		t.Error("dialector.DSN is empty")
	}
}

func TestDialector_QuoteTo(t *testing.T) {
	testdatas := []struct {
		raw    string
		expect string
	}{
		{"datadase.tableUser", "`datadase`.`tableUser`"},
		{"datadase.table`User", "`datadase`.`table``User`"},
		{"`a`.`b`", "`a`.`b`"},
		{"`a`.b`", "`a`.`b```"},
		{"a.`b`", "`a`.`b`"},
		{"`a`.b`c", "`a`.`b``c`"},
		{"`a`.`b`c`", "`a`.`b``c`"},
		{"`a`.b", "`a`.`b`"},
		{"`ab`", "`ab`"},
		{"`a``b`", "`a``b`"},
		{"`a```b`", "`a````b`"},
		{"a`b", "`a``b`"},
		{"ab", "`ab`"},
		{"`a.b`", "`a.b`"},
		{"a.b", "`a`.`b`"},
	}

	dailor := Open("")
	for _, item := range testdatas {
		buf := &bytes.Buffer{}
		dailor.QuoteTo(buf, item.raw)
		if buf.String() != item.expect {
			t.Errorf("quote %q fail, got %q, expect %q", item.raw, buf.String(), item.expect)
		}
	}
}

// BenchmarkDialector_QuoteTo
// Result:
// goos: darwin
// goarch: amd64
// pkg: gorm.io/driver/mysql
// cpu: Intel(R) Core(TM) i7-8750H CPU @ 2.20GHz
// BenchmarkDialector_QuoteTo               9184232               113.2 ns/op
// BenchmarkDialector_QuoteTo-2             9782818               112.3 ns/op
// BenchmarkDialector_QuoteTo-4            10726722               109.0 ns/op
// BenchmarkDialector_QuoteTo-8             9656778               113.1 ns/op
// BenchmarkDialector_QuoteTo-12           10729615               112.7 ns/op
func BenchmarkDialector_QuoteTo(b *testing.B) {
	dailor := Open("")
	buf := &bytes.Buffer{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dailor.QuoteTo(buf, "datadase.table`User")
		buf.Reset()
	}
}

func TestCheckVersion(t *testing.T) {
	versions := map[string]string{
		"5.6.1":  "5.6",
		"5.10.2": "5.6",
		"5.10":   "5.6",
		"10.6.26-MariaDB-1:10.4.26+maria~ubu2004": "10.6",
		"10.6.26-MariaDB-1:10.4.26+maria~ubu2005": "10.6.3",
		"10.4.26-MariaDB-1:10.4.26+maria~ubu2004": "5.6",
	}

	for k, v := range versions {
		if !checkVersion(k, v) || checkVersion(v, k) {
			t.Fatalf("returns %v when comparing %v, %v", checkVersion(k, v), k, v)
		}
	}
}

type limitTestBuilder struct {
	bytes.Buffer
	vars []interface{}
}

func (b *limitTestBuilder) WriteQuoted(field interface{}) {}
func (b *limitTestBuilder) AddVar(writer clause.Writer, vars ...interface{}) {
	for _, v := range vars {
		b.vars = append(b.vars, v)
		writer.WriteString("?")
	}
}
func (b *limitTestBuilder) AddError(err error) error { return err }

func TestClauseBuilders_LimitOffsetWithoutLimit(t *testing.T) {
	dialector := &Dialector{Config: &Config{}}
	builders := dialector.ClauseBuilders()
	build, ok := builders[ClauseLimit]
	if !ok {
		t.Fatal("no LIMIT clause builder registered")
	}
	limit := 10
	tests := []struct {
		name string
		expr clause.Limit
		want string
		vars []interface{}
	}{
		{"offset without limit", clause.Limit{Offset: 3}, "LIMIT 18446744073709551615 OFFSET ?", []interface{}{3}},
		{"limit and offset", clause.Limit{Limit: &limit, Offset: 3}, "LIMIT ? OFFSET ?", []interface{}{10, 3}},
		{"limit only", clause.Limit{Limit: &limit}, "LIMIT ?", []interface{}{10}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := &limitTestBuilder{}
			c := clause.Clause{Name: "LIMIT"}
			tc.expr.MergeClause(&c)
			build(c, b)
			if b.String() != tc.want {
				t.Errorf("got %q, want %q", b.String(), tc.want)
			}
			if len(b.vars) != len(tc.vars) {
				t.Fatalf("got vars %v, want %v", b.vars, tc.vars)
			}
			for i := range tc.vars {
				if b.vars[i] != tc.vars[i] {
					t.Errorf("var %d: got %v, want %v", i, b.vars[i], tc.vars[i])
				}
			}
		})
	}
}
