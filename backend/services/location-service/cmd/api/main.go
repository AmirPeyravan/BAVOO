package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/bavoo/bavoo/packages/shared-technical-libraries/auth"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/config"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/db"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/httpx"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/id"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/logger"
	"github.com/bavoo/bavoo/services/location-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const liveDriversGeoKey = "drivers:live:geo"

func main() {
	log := logger.New("location-service", config.EnvString("LOG_LEVEL", "info"))
	ctx := context.Background()

	pool, err := db.NewPool(ctx, config.EnvString("DATABASE_URL", "postgres://location_user:location_pass@localhost:5432/location_db?sslmode=disable"))
	if err != nil {
		log.Error("db_connect_failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, "./migrations"); err != nil {
		log.Error("migrations_failed", "err", err)
		os.Exit(1)
	}
	_ = seedLocations(ctx, pool)

	opt, err := redis.ParseURL(config.EnvString("REDIS_URL", "redis://localhost:6379/2"))
	if err != nil {
		log.Error("redis_url_invalid", "err", err)
		os.Exit(1)
	}
	rdb := redis.NewClient(opt)
	defer rdb.Close()

	verifier := auth.NewJWKSVerifier(config.EnvString("JWKS_URL", "http://localhost:8081/.well-known/jwks.json"))
	authMW := auth.Middleware(verifier)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "location-service"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
		if err := rdb.Ping(r.Context()).Err(); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not_ready", "redis unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// Driver live GPS update (Redis ephemeral)
	mux.Handle("POST /api/v1/locations/drivers/me/location", authMW(auth.RequirePermission("location:update_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			Latitude        float64 `json:"latitude"`
			Longitude       float64 `json:"longitude"`
			Heading         float64 `json:"heading"`
			ServiceTypeCode string  `json:"service_type_code"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
			return
		}
		if req.ServiceTypeCode == "" {
			req.ServiceTypeCode = "standard"
		}
		pipe := rdb.TxPipeline()
		pipe.GeoAdd(r.Context(), liveDriversGeoKey, &redis.GeoLocation{
			Name:      claims.Subject,
			Longitude: req.Longitude,
			Latitude:  req.Latitude,
		})
		pKey := fmt.Sprintf("driver:presence:%s", claims.Subject)
		pipe.HSet(r.Context(), pKey, map[string]any{
			"lat":               req.Latitude,
			"lng":               req.Longitude,
			"heading":           req.Heading,
			"service_type_code": req.ServiceTypeCode,
			"updated_at":        time.Now().UTC().Format(time.RFC3339),
		})
		pipe.Expire(r.Context(), pKey, 2*time.Minute)
		if _, err := pipe.Exec(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "redis_error", "failed to update location")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"updated": true})
	})))

	// Nearby drivers search (used by dispatch-service)
	mux.HandleFunc("GET /api/v1/locations/drivers/nearby", func(w http.ResponseWriter, r *http.Request) {
		lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
		lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
		rad, err := strconv.ParseFloat(r.URL.Query().Get("radius_km"), 64)
		if err != nil || rad <= 0 {
			rad = 10
		}
		locs, err := rdb.GeoSearchLocation(r.Context(), liveDriversGeoKey, &redis.GeoSearchLocationQuery{
			GeoSearchQuery: redis.GeoSearchQuery{
				Longitude:  lng,
				Latitude:   lat,
				Radius:     rad,
				RadiusUnit: "km",
				Sort:       "ASC",
				Count:      20,
			},
			WithCoord: true,
			WithDist:  true,
		}).Result()
		if err != nil {
			httpx.WriteJSON(w, http.StatusOK, map[string]any{"drivers": []any{}})
			return
		}
		var drivers []map[string]any
		for _, loc := range locs {
			pKey := fmt.Sprintf("driver:presence:%s", loc.Name)
			exists, _ := rdb.Exists(r.Context(), pKey).Result()
			if exists == 0 {
				continue
			}
			svcType, _ := rdb.HGet(r.Context(), pKey, "service_type_code").Result()
			drivers = append(drivers, map[string]any{
				"driver_account_id": loc.Name,
				"latitude":          loc.Latitude,
				"longitude":         loc.Longitude,
				"distance_km":       loc.Dist,
				"service_type_code": svcType,
			})
		}
		if drivers == nil {
			drivers = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"drivers": drivers})
	})

	// Get assigned driver live location
	mux.Handle("GET /api/v1/locations/drivers/{accountId}", authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accID := r.PathValue("accountId")
		pKey := fmt.Sprintf("driver:presence:%s", accID)
		data, err := rdb.HGetAll(r.Context(), pKey).Result()
		if err != nil || len(data) == 0 {
			httpx.WriteError(w, http.StatusNotFound, "location_unavailable", "driver live location not available")
			return
		}
		lat, _ := strconv.ParseFloat(data["lat"], 64)
		lng, _ := strconv.ParseFloat(data["lng"], 64)
		heading, _ := strconv.ParseFloat(data["heading"], 64)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"driver_account_id": accID,
			"latitude":          lat,
			"longitude":         lng,
			"heading":           heading,
			"updated_at":        data["updated_at"],
		})
	})))

	// List POIs & exact entrances
	mux.HandleFunc("GET /api/v1/locations/pois", func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), `
			SELECT pp.id, pp.name, pp.category, pp.address, pp.latitude, pp.longitude
			FROM pickup_points pp
			ORDER BY pp.name ASC
		`)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var pois []map[string]any
		for rows.Next() {
			var pid, name, cat, addr string
			var lat, lng float64
			if err := rows.Scan(&pid, &name, &cat, &addr, &lat, &lng); err != nil {
				continue
			}
			eRows, _ := pool.Query(r.Context(), `
				SELECT id, entrance_name, latitude, longitude
				FROM poi_entrances WHERE pickup_point_id = $1
			`, pid)
			var entrances []map[string]any
			if eRows != nil {
				for eRows.Next() {
					var eid, ename string
					var elat, elng float64
					if err := eRows.Scan(&eid, &ename, &elat, &elng); err == nil {
						entrances = append(entrances, map[string]any{
							"id": eid, "entrance_name": ename, "latitude": elat, "longitude": elng,
						})
					}
				}
				eRows.Close()
			}
			if entrances == nil {
				entrances = []map[string]any{}
			}
			pois = append(pois, map[string]any{
				"id": pid, "name": name, "category": cat, "address": addr,
				"latitude": lat, "longitude": lng, "entrances": entrances,
			})
		}
		if pois == nil {
			pois = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"pois": pois})
	})

	// Route & ETA estimation
	mux.HandleFunc("POST /api/v1/locations/route-estimate", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			PickupLat  float64 `json:"pickup_lat"`
			PickupLng  float64 `json:"pickup_lng"`
			DropoffLat float64 `json:"dropoff_lat"`
			DropoffLng float64 `json:"dropoff_lng"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
			return
		}
		dist, dur := domain.EstimateRoute(req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"distance_meters":  dist,
			"duration_seconds": dur,
		})
	})

	port := config.EnvString("PORT", "8086")
	handler := httpx.RecoverMiddleware(log)(httpx.RequestIDMiddleware(log)(mux))
	if err := httpx.ServeWithGracefulShutdown(":"+port, handler, log); err != nil {
		log.Error("server_error", "err", err)
		os.Exit(1)
	}
}

func seedLocations(ctx context.Context, pool *pgxpool.Pool) error {
	var cnt int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM pickup_points`).Scan(&cnt); err != nil || cnt > 0 {
		return err
	}
	areaID := id.NewV7()
	_, _ = pool.Exec(ctx, `
		INSERT INTO service_areas (id, code, name, boundary_geojson)
		VALUES ($1, 'tehran_metro', 'Tehran Metro', '{"type":"Polygon","coordinates":[[[51.10,35.55],[51.60,35.55],[51.60,35.85],[51.10,35.85],[51.10,35.55]]]}'::jsonb)
		ON CONFLICT (code) DO NOTHING
	`, areaID)

	airportID := id.NewV7()
	_, _ = pool.Exec(ctx, `
		INSERT INTO pickup_points (id, name, category, address, latitude, longitude)
		VALUES ($1, 'Mehrabad International Airport', 'airport', 'Meraj Blvd, Tehran', 35.6892, 51.3134)
	`, airportID)
	_, _ = pool.Exec(ctx, `
		INSERT INTO poi_entrances (id, pickup_point_id, entrance_name, latitude, longitude)
		VALUES
			($1, $2, 'Terminal 1 & 2 - Arrivals', 35.6901, 51.3142),
			($3, $2, 'Terminal 4 - Departures Gate', 35.6884, 51.3118)
	`, id.NewV7(), airportID, id.NewV7())

	stationID := id.NewV7()
	_, _ = pool.Exec(ctx, `
		INSERT INTO pickup_points (id, name, category, address, latitude, longitude)
		VALUES ($1, 'Azadi Square', 'landmark', 'Azadi Sq, Tehran', 35.6997, 51.3380)
	`, stationID)
	_, _ = pool.Exec(ctx, `
		INSERT INTO poi_entrances (id, pickup_point_id, entrance_name, latitude, longitude)
		VALUES ($1, $2, 'North Taxi Stand', 35.7005, 51.3385)
	`, id.NewV7(), stationID)

	valiasrID := id.NewV7()
	_, _ = pool.Exec(ctx, `
		INSERT INTO pickup_points (id, name, category, address, latitude, longitude)
		VALUES ($1, 'Valiasr Square', 'transit', 'Valiasr St, Tehran', 35.7117, 51.4070)
	`, valiasrID)
	_, _ = pool.Exec(ctx, `
		INSERT INTO poi_entrances (id, pickup_point_id, entrance_name, latitude, longitude)
		VALUES ($1, $2, 'Metro Exit B', 35.7121, 51.4074)
	`, id.NewV7(), valiasrID)
	return nil
}
