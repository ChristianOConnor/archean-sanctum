package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Container holds file info for a collection.
type Container struct {
	ent.Schema
}

func (Container) Fields() []ent.Field {
	return []ent.Field{
		field.String("filename").NotEmpty().
			Comment("Original file name"),
		field.String("filehash").NotEmpty().
			Comment("SHA-256 (or SHA3-256) of the file"),
	}
}

func (Container) Edges() []ent.Edge {
	return []ent.Edge{
		// Many containers → one user (profile)
		edge.From("user", User.Type).
			Ref("containers").
			Unique().
			Required(),

		// Many-to-many: containers can belong to many inscriptions (group or single)
		edge.From("inscriptions", Inscription.Type).
			Ref("containers"),
	}
}
