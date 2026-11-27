package model

import "github.com/jackc/pgx/v5/pgxpool"

func CreateSchema(pool *pgxpool.Pool) error {
	creators := []func(*pgxpool.Pool) error{
		CreateUserschema,
		CreateDeviceReferenceTables,
		CreateDevicesTable,
		CreateTelemetryTable,
	}
	for _, create := range creators {
		if err := create(pool); err != nil {
			return err
		}
	}
	return nil
}
