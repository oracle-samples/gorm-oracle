package oracle

import (
	"testing"

	"gorm.io/gorm"
)

type fetchUser struct {
	ID   int
	Name string
}

func TestLimitAndOffsetAddNoOrderBy(t *testing.T) {
	db, err := gorm.Open(New(Config{}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	tests := []struct {
		name  string
		query func(tx *gorm.DB) *gorm.DB
		sql   string
	}{
		{
			name: "limit",
			query: func(tx *gorm.DB) *gorm.DB {
				return tx.Model(&fetchUser{}).Limit(10).Find(&[]fetchUser{})
			},
			sql: `SELECT * FROM "fetch_users" FETCH NEXT 10 ROWS ONLY`,
		},
		{
			name: "offset",
			query: func(tx *gorm.DB) *gorm.DB {
				return tx.Model(&fetchUser{}).Offset(5).Find(&[]fetchUser{})
			},
			sql: `SELECT * FROM "fetch_users" OFFSET 5 ROWS `,
		},
		{
			name: "group by",
			query: func(tx *gorm.DB) *gorm.DB {
				return tx.Model(&fetchUser{}).Select(`"name", count(*)`).Group(`"name"`).Limit(10).Find(&[]map[string]interface{}{})
			},
			sql: `SELECT "name", count(*) FROM "fetch_users" GROUP BY "name" FETCH NEXT 10 ROWS ONLY`,
		},
		{
			name: "distinct",
			query: func(tx *gorm.DB) *gorm.DB {
				return tx.Model(&fetchUser{}).Distinct(`"name"`).Limit(10).Find(&[]map[string]interface{}{})
			},
			sql: `SELECT DISTINCT "name" FROM "fetch_users" FETCH NEXT 10 ROWS ONLY`,
		},
		{
			name: "join",
			query: func(tx *gorm.DB) *gorm.DB {
				return tx.Model(&fetchUser{}).Select(`"fetch_users"."name"`).
					Joins(`JOIN "fetch_pets" ON "fetch_pets"."user_id" = "fetch_users"."id"`).Limit(10).Find(&[]map[string]interface{}{})
			},
			sql: `SELECT "fetch_users"."name" FROM "fetch_users" JOIN "fetch_pets" ON "fetch_pets"."user_id" = "fetch_users"."id" FETCH NEXT 10 ROWS ONLY`,
		},
		{
			name: "explicit order",
			query: func(tx *gorm.DB) *gorm.DB {
				return tx.Model(&fetchUser{}).Order(`"name"`).Offset(5).Limit(1).Find(&[]fetchUser{})
			},
			sql: `SELECT * FROM "fetch_users" ORDER BY "name" OFFSET 5 ROWS FETCH NEXT 1 ROW ONLY`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := db.ToSQL(tt.query); got != tt.sql {
				t.Errorf("got  %s\nwant %s", got, tt.sql)
			}
		})
	}
}
