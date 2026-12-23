package postgres

import (
	"context"

	"github.com/bavoo/bavoo/packages/shared-technical-libraries/id"
	"github.com/jackc/pgx/v5/pgxpool"
)

var rolePerms = map[string][]string{
	"passenger": {
		"passenger.profile:manage_own", "ride:request", "ride:read_own",
		"ride:cancel_own", "ride:rate_own", "pricing:quote",
		"wallet:read_own", "payment:pay_own",
	},
	"driver": {
		"ride:read_own", "ride:cancel_own", "driver.application:submit",
		"driver.profile:manage_own", "driver.availability:manage_own",
		"dispatch.offer:respond_own", "location:update_own", "wallet:read_own",
	},
	"support_agent":           {"ride:read_all", "support:manage", "moderation:act"},
	"safety_agent":            {"ride:read_all", "ride:intervene", "safety:manage", "moderation:act", "audit:read"},
	"operations_manager":      {"ride:read_all", "ride:intervene", "pricing:quote", "pricing:configure", "location:manage_zones", "support:manage", "safety:manage", "moderation:act", "audit:read"},
	"driver_onboarding_agent": {"driver.onboarding:review", "driver.onboarding:approve", "moderation:act"},
	"finance_operator":        {"ride:read_all", "finance:refund", "finance:settlements", "audit:read"},
	"super_admin":             {"identity.roles:assign", "audit:read"},
}

func SeedRBAC(ctx context.Context, pool *pgxpool.Pool) error {
	for roleName, perms := range rolePerms {
		var roleID = id.NewV7()
		_, err := pool.Exec(ctx, `
			INSERT INTO roles (id, name, description)
			VALUES ($1, $2, $3)
			ON CONFLICT (name) DO NOTHING
		`, roleID, roleName, roleName+" business role")
		if err != nil {
			return err
		}
		if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE name = $1`, roleName).Scan(&roleID); err != nil {
			return err
		}

		for _, permCode := range perms {
			permID := id.NewV7()
			_, err := pool.Exec(ctx, `
				INSERT INTO permissions (id, code, description)
				VALUES ($1, $2, $3)
				ON CONFLICT (code) DO NOTHING
			`, permID, permCode, permCode)
			if err != nil {
				return err
			}
			if err := pool.QueryRow(ctx, `SELECT id FROM permissions WHERE code = $1`, permCode).Scan(&permID); err != nil {
				return err
			}
			_, err = pool.Exec(ctx, `
				INSERT INTO role_permissions (role_id, permission_id)
				VALUES ($1, $2)
				ON CONFLICT DO NOTHING
			`, roleID, permID)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
