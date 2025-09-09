package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.Int("age").
			Optional(), // ← allow it to be unset
		field.Bool("testnet").
			Default(false).
			Comment("Whether this profile uses testnet"),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		// A user can have multiple wallets
		edge.To("wallets", Wallet.Type),
		// A user can also own multiple containers
		edge.To("containers", Container.Type),
		// And user's inscriptions
		edge.To("inscriptions", Inscription.Type),
	}
}
