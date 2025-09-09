package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Wallet holds the schema definition for the Wallet entity.
type Wallet struct {
	ent.Schema
}

func (Wallet) Fields() []ent.Field {
	return []ent.Field{
		field.String("label").NotEmpty().Comment("User-visible name for this wallet"),
		field.String("address").
			NotEmpty().
			Unique().
			Comment("Bech32m Taproot address"),
		field.String("private_key").
			Sensitive().
			NotEmpty().
			Comment("Hex-encoded 32-byte secp256k1 key"),
		field.Bool("testnet").
			Default(false).
			Comment("Whether this wallet is a testnet wallet"),
		field.Bool("active").
			Default(true).
			Comment("Whether this wallet is the current active one for its owner context"),
	}
}

func (Wallet) Edges() []ent.Edge {
	return []ent.Edge{
		// A wallet belongs to exactly one User (nullable by default)
		edge.From("user", User.Type).
			Ref("wallets").
			Unique(),
	}
}
