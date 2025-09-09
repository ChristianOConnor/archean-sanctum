package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Inscription represents an on-chain record; can be single or a group of containers.
type Inscription struct {
	ent.Schema
}

func (Inscription) Fields() []ent.Field {
	return []ent.Field{
		field.String("txid").
			Optional().
			Comment("Transaction ID once broadcast"),
		field.String("fund_txid").
			Optional().
			Comment("TXID of the funding transaction to the tapscript address"),
		field.String("spend_txid").
			Optional().
			Comment("TXID of the tapscript spend to the deposit address"),
		field.Bool("funded").
			Default(false).
			Comment("Whether the tapscript address has been funded"),
		field.Bool("spent").
			Default(false).
			Comment("Whether the inscription has been spent to the deposit address"),

		// Tapscript-related
		field.String("tapscript_private_key").
			Optional().
			Comment("Hex-encoded private key whose x-only pubkey is used in tapscript"),
		field.String("tapscript_address").
			Optional().
			Comment("Taproot address committed to the tapscript leaf (reveals content on spend)"),
		field.String("deposit_private_key").
			Optional().
			Comment("Hex-encoded private key for the final deposit address (keypath spend)"),
		field.String("deposit_address").
			Optional().
			Comment("Destination address for tapscript spend (keypath P2TR)"),

		// Group support
		field.Bool("group").
			Default(false).
			Comment("True if this inscription represents a group of containers"),
		field.String("group_hash").
			Optional().
			Comment("Hash of the concatenated container hashes for group inscriptions"),
	}
}

func (Inscription) Edges() []ent.Edge {
	return []ent.Edge{
		// many inscriptions → one user
		edge.From("user", User.Type).
			Ref("inscriptions").
			Unique().
			Required(),

		// many-to-many: inscriptions can reference multiple containers
		edge.To("containers", Container.Type),
	}
}
