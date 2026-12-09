// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rediscache


type RedisCachePatchSchedule struct {
	// The Weekday name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#day_of_week RedisCache#day_of_week}
	DayOfWeek *string `field:"required" json:"dayOfWeek" yaml:"dayOfWeek"`
	// The ISO 8601 timespan which specifies the amount of time the Redis Cache can be updated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#maintenance_window RedisCache#maintenance_window}
	MaintenanceWindow *string `field:"optional" json:"maintenanceWindow" yaml:"maintenanceWindow"`
	// The Start Hour for maintenance in UTC.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#start_hour_utc RedisCache#start_hour_utc}
	StartHourUtc *float64 `field:"optional" json:"startHourUtc" yaml:"startHourUtc"`
}

