# Roles & Permissions (RBAC Matrix)

Bavoo Taxi enforces server-side RBAC with **8 business roles**. A single `account_id` may hold multiple roles (e.g. both `passenger` and `driver`). Resource-level ownership checks are enforced in every domain service (e.g. a passenger can only read/cancel their own rides; a driver can only accept offers assigned to them).

## 1. Roles

| Role Key | Display Name | Scope |
|---|---|---|
| `passenger` | Passenger | Request and manage own rides, profile, wallet |
| `driver` | Driver | Onboarding, availability, accept/complete rides, earnings |
| `support_agent` | Support Agent | Customer support tickets & ride complaints |
| `safety_agent` | Safety Agent | Emergency SOS & safety incident management |
| `operations_manager` | Operations Manager | Live monitoring, service zones, operational configuration |
| `driver_onboarding_agent` | Driver Onboarding Agent | Review driver applications, documents, approve/reject |
| `finance_operator` | Finance Operator | Refunds, commissions, driver settlements, reconciliation |
| `super_admin` | Super Admin | Platform-wide administration & role assignment (all actions audited) |

## 2. Permission Matrix

| Permission | `passenger` | `driver` | `support_agent` | `safety_agent` | `operations_manager` | `driver_onboarding_agent` | `finance_operator` | `super_admin` |
|---|:---:|:---:|:---:|:---:|:---:|:---:|:---:|:---:|
| `passenger.profile:manage_own` | ✅ | | | | | | | ✅ |
| `ride:request` | ✅ | | | | | | | ✅ |
| `ride:read_own` | ✅ | ✅ | | | | | | ✅ |
| `ride:cancel_own` | ✅ | ✅ | | | | | | ✅ |
| `ride:rate_own` | ✅ | | | | | | | ✅ |
| `ride:read_all` | | | ✅ | ✅ | ✅ | | ✅ | ✅ |
| `ride:intervene` | | | | ✅ | ✅ | | | ✅ |
| `pricing:quote` | ✅ | | | | ✅ | | | ✅ |
| `pricing:configure` | | | | | ✅ | | | ✅ |
| `driver.application:submit` | | ✅ | | | | | | ✅ |
| `driver.profile:manage_own` | | ✅ | | | | | | ✅ |
| `driver.availability:manage_own` | | ✅ | | | | | | ✅ |
| `driver.onboarding:review` | | | | | | ✅ | | ✅ |
| `driver.onboarding:approve` | | | | | | ✅ | | ✅ |
| `dispatch.offer:respond_own` | | ✅ | | | | | | ✅ |
| `location:update_own` | | ✅ | | | | | | ✅ |
| `location:manage_zones` | | | | | ✅ | | | ✅ |
| `wallet:read_own` | ✅ | ✅ | | | | | | ✅ |
| `payment:pay_own` | ✅ | | | | | | | ✅ |
| `finance:refund` | | | | | | | ✅ | ✅ |
| `finance:settlements` | | | | | | | ✅ | ✅ |
| `support:manage` | | | ✅ | | ✅ | | | ✅ |
| `safety:manage` | | | | ✅ | ✅ | | | ✅ |
| `moderation:act` | | | ✅ | ✅ | ✅ | ✅ | | ✅ |
| `identity.roles:assign` | | | | | | | | ✅ |
| `audit:read` | | | | ✅ | ✅ | | ✅ | ✅ |

## 3. Enforcement Rules

- Users can **never** assign themselves privileged roles (`support_agent`, `safety_agent`, `operations_manager`, `driver_onboarding_agent`, `finance_operator`, `super_admin`).
- `super_admin` actions require an `admin_audit_logs` entry in `operations_db`.
