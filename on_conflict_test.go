package mysql

import (
	"strings"
	"testing"

	"github.com/ormy-go/ormy"
	"github.com/ormy-go/ormy/clause"
)

func TestDoNothingAssignment(t *testing.T) {
	db, err := ormy.Open(New(Config{SkipInitializeWithVersion: true}), &ormy.Config{
		DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })

	type Item struct {
		ID       uint
		Computed string `gorm:"->"`
		Code     string `gorm:"size:64;uniqueIndex"`
	}
	type CreateOnly struct {
		ID   uint
		Code string `gorm:"<-:create;size:64;uniqueIndex"`
	}
	type KeyOnly struct{ ID uint }
	type NaturalKey struct {
		Code string `gorm:"primaryKey"`
	}
	for _, tc := range []struct {
		model any
		want  string
	}{
		{&[]Item{{Code: "a"}, {Code: "a"}}, "`code`=`code`"},
		{&[]CreateOnly{{Code: "a"}, {Code: "a"}}, "`code`=`code`"},
		{&KeyOnly{ID: 1}, "`id`=`id`"},
		{&NaturalKey{Code: "a"}, "`code`=`code`"},
	} {
		tx := db.Clauses(clause.OnConflict{DoNothing: true}).Create(tc.model)
		if tx.Error != nil {
			t.Fatal(tx.Error)
		}
		if sql := tx.Statement.SQL.String(); !strings.HasSuffix(sql, "ON DUPLICATE KEY UPDATE "+tc.want) {
			t.Errorf("got %s, want assignment %s", sql, tc.want)
		}
	}
}
