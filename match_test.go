package reltest

import (
	"testing"

	"github.com/go-rel/rel"
	"github.com/go-rel/rel/where"
	"github.com/stretchr/testify/assert"
)

func TestMatchFilterQuery_concrete_values(t *testing.T) {
	assert.True(t, matchFilterQuery(where.InInt("id", []int{1}), where.InInt("id", []int{1})))
	assert.True(t, matchFilterQuery(where.In("id", 1), where.InInt("id", []int{1})))
	assert.True(t, matchFilterQuery(where.Eq("id", 1), where.Eq("id", 1)))
	assert.False(t, matchFilterQuery(where.Eq("id", 1).And(where.Eq("title", "book")), where.Eq("id", 1)))
	assert.False(t, matchFilterQuery(where.InInt("id", []int{1}), where.Eq("id", 1)))
	assert.False(t, matchFilterQuery(where.Eq("id", "1"), where.Eq("id", 1)))
	assert.False(t, matchFilterQuery(where.Eq("id", "1"), where.Eq("title", "1")))
}

func TestMatchEntity(t *testing.T) {
	assert.True(t, matchEntity(nil, &Book{ID: 1}))
	assert.True(t, matchEntity(&Book{ID: 1}, &Book{ID: 1}))
	assert.True(t, matchEntity(Book{ID: 1}, &Book{ID: 1}))
	assert.True(t, matchEntity([]Book{{ID: 1}}, &[]Book{{ID: 1}}))
	assert.False(t, matchEntity(Book{ID: 1}, &Book{ID: 1, Title: "book"}))
	assert.False(t, matchEntity(Book{}, (*Book)(nil)))
	assert.False(t, matchEntity(Book{}, nil))
	assert.False(t, matchEntity((*Book)(nil), new(*Book)))
}

func TestMatchContains(t *testing.T) {
	assert.True(t, matchContains(&Book{ID: 1}, &Book{ID: 1}))
	assert.True(t, matchContains(Book{ID: 1}, Book{ID: 1}))
	assert.True(t, matchContains(Book{ID: 1}, &Book{ID: 1}))
	assert.True(t, matchContains(&Book{ID: 1}, Book{ID: 1}))
	assert.True(t, matchContains(Book{}, Book{ID: 1, Title: "book"}))
	assert.True(t, matchContains(Book{ID: 1}, Book{ID: 1, Title: "book"}))
	assert.True(t, matchContains(Book{Title: "book"}, Book{ID: 1, Title: "book"}))
	assert.False(t, matchContains(Book{ID: 2}, Book{ID: 1, Title: "book"}))
	assert.False(t, matchContains(Book{Title: "paper"}, Book{ID: 1, Title: "book"}))
}

func TestMatchMutators(t *testing.T) {
	assert.True(t, matchMutators(nil, nil))
	assert.False(t, matchMutators(nil, []rel.Mutator{rel.Set("a", 1)}))

	assert.True(t, matchMutators([]rel.Mutator{rel.Set("a", 1)}, []rel.Mutator{rel.Set("a", 1)}))
	assert.True(t, matchMutators([]rel.Mutator{rel.Set("a", "a"), rel.Inc("b")}, []rel.Mutator{rel.Set("a", "a"), rel.Inc("b")}))
	assert.False(t, matchMutators([]rel.Mutator{rel.Set("a", 1)}, []rel.Mutator{rel.Set("a", "1")}))

	assert.True(t, matchMutators([]rel.Mutator{rel.Map{"a": 1}}, []rel.Mutator{rel.Map{"a": 1}}))
	assert.False(t, matchMutators([]rel.Mutator{rel.Map{"a": "1"}}, []rel.Mutator{rel.Map{"a": 1}}))

	assert.True(t, matchMutators([]rel.Mutator{rel.Cascade(true)}, []rel.Mutator{rel.Cascade(true)}))
	assert.False(t, matchMutators([]rel.Mutator{rel.Cascade(false)}, []rel.Mutator{rel.Cascade(true)}))

	var (
		bookA, bookB Book
		chA          = rel.NewChangeset(&bookA)
		chB          = rel.NewChangeset(&bookB)
	)
	bookA.Title = "Golang"
	bookB.Title = "Golang"
	assert.True(t, matchMutators([]rel.Mutator{chA}, []rel.Mutator{chB}))

	bookA.Author.Name = "A Name"
	bookB.Author.Name = "B Name"
	assert.False(t, matchMutators([]rel.Mutator{chA}, []rel.Mutator{chB}))
}

func TestMatchMutates(t *testing.T) {
	assert.True(t, matchMutates(nil, nil))
	assert.False(t, matchMutates(nil, []rel.Mutate{rel.Set("a", 1)}))

	assert.True(t, matchMutates([]rel.Mutate{rel.Set("a", 1)}, []rel.Mutate{rel.Set("a", 1)}))
	assert.True(t, matchMutates([]rel.Mutate{rel.Set("a", "a"), rel.Inc("b")}, []rel.Mutate{rel.Set("a", "a"), rel.Inc("b")}))
	assert.False(t, matchMutates([]rel.Mutate{rel.Set("a", 1)}, []rel.Mutate{rel.Set("a", "1")}))
	assert.False(t, matchMutates([]rel.Mutate{rel.Set("a", 1)}, []rel.Mutate{rel.Inc("a")}))

	assert.True(t, matchMutates([]rel.Mutate{rel.Set("a", Any)}, []rel.Mutate{rel.Set("a", 1)}))
	assert.True(t, matchMutates([]rel.Mutate{rel.SetFragment("a", 1, 2)}, []rel.Mutate{rel.SetFragment("a", 1, 2)}))
	assert.True(t, matchMutates([]rel.Mutate{rel.SetFragment("a", 1, Any)}, []rel.Mutate{rel.SetFragment("a", 1, 2)}))
	assert.False(t, matchMutates([]rel.Mutate{rel.SetFragment("a", 1, 3)}, []rel.Mutate{rel.SetFragment("a", 1, 2)}))
	assert.False(t, matchMutates([]rel.Mutate{rel.SetFragment("a", 1)}, []rel.Mutate{rel.SetFragment("a", 1, 2)}))
}

func TestMatchFilterQuery_subQuery(t *testing.T) {
	query := rel.Select("id").From("users")

	for _, value := range []any{query, rel.Any(query)} {
		assert.True(t, matchFilterQuery(where.Eq("owner_id", value), where.Eq("owner_id", value)))
		assert.False(t, matchFilterQuery(where.Eq("owner_id", value), where.Ne("owner_id", value)))
		assert.False(t, matchFilterQuery(where.Eq("owner_id", value), where.Eq("title", value)))
		assert.False(t, matchFilterQuery(where.Eq("owner_id", value), where.Eq("owner_id", 1)))
	}

	assert.False(t, matchFilterQuery(where.Eq("owner_id", rel.Any(query)), where.Eq("owner_id", rel.All(query))))
}

func TestMatchJoinQuery_filter(t *testing.T) {
	var (
		active = where.Eq("users.active", true)
		joins  = func(query rel.Query) []rel.JoinQuery { return query.JoinQuery }
		from   = rel.From("books")
	)

	assert.True(t, matchJoinQuery(joins(from.JoinOn("users", "a", "b", active)), joins(from.JoinOn("users", "a", "b", active))))
	assert.True(t, matchJoinQuery(joins(from.JoinOn("users", "a", "b", where.Eq("users.active", Any))), joins(from.JoinOn("users", "a", "b", active))))
	assert.False(t, matchJoinQuery(joins(from.JoinOn("users", "a", "b", active)), joins(from.JoinOn("users", "a", "b"))))
	assert.False(t, matchJoinQuery(joins(from.JoinOn("users", "a", "b")), joins(from.JoinOn("users", "a", "b", active))))

	assert.True(t, matchJoinQuery(joins(from.JoinAssoc("author", active)), joins(from.JoinAssoc("author", active))))
	assert.False(t, matchJoinQuery(joins(from.JoinAssoc("author", active)), joins(from.JoinAssoc("author"))))
	assert.False(t, matchJoinQuery(joins(from.JoinAssoc("author")), joins(from.JoinAssocWith("LEFT JOIN", "author"))))
}
