// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterMaintenanceWindowAutoUpgrade struct {
	// The duration of the window for maintenance to run in hours.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#duration KubernetesCluster#duration}
	Duration *float64 `field:"required" json:"duration" yaml:"duration"`
	// Frequency of maintenance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#frequency KubernetesCluster#frequency}
	Frequency *string `field:"required" json:"frequency" yaml:"frequency"`
	// The interval for maintenance runs. Depending on the frequency this interval is week or month based.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#interval KubernetesCluster#interval}
	Interval *float64 `field:"required" json:"interval" yaml:"interval"`
	// The day of the month for the maintenance run.
	//
	// Required in combination with AbsoluteMonthly frequency. Value between 0 and 31 (inclusive).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#day_of_month KubernetesCluster#day_of_month}
	DayOfMonth *float64 `field:"optional" json:"dayOfMonth" yaml:"dayOfMonth"`
	// The day of the week for the maintenance run. Required in combination with weekly frequency.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#day_of_week KubernetesCluster#day_of_week}
	DayOfWeek *string `field:"optional" json:"dayOfWeek" yaml:"dayOfWeek"`
	// not_allowed block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#not_allowed KubernetesCluster#not_allowed}
	NotAllowed interface{} `field:"optional" json:"notAllowed" yaml:"notAllowed"`
	// The date on which the maintenance window begins to take effect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#start_date KubernetesCluster#start_date}
	StartDate *string `field:"optional" json:"startDate" yaml:"startDate"`
	// The time for maintenance to begin, based on the timezone determined by `utc_offset`. Format is `HH:mm`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#start_time KubernetesCluster#start_time}
	StartTime *string `field:"optional" json:"startTime" yaml:"startTime"`
	// Used to determine the timezone for cluster maintenance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#utc_offset KubernetesCluster#utc_offset}
	UtcOffset *string `field:"optional" json:"utcOffset" yaml:"utcOffset"`
	// The instance of the allowed days specified in `day_of_week` on which the maintenance occurs.
	//
	// Required in combination with relative monthly frequency.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#week_index KubernetesCluster#week_index}
	WeekIndex *string `field:"optional" json:"weekIndex" yaml:"weekIndex"`
}

