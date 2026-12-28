package awstimestream


// The maintenance schedule for the InfluxDB cluster.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_timestream as timestream } from '@aws-cdk/cfn-property-mixins';
//   const maintenanceScheduleProperty: timestream.CfnInfluxDBClusterPropsMixin.MaintenanceScheduleProperty = {
//     preferredMaintenanceWindow: 'preferredMaintenanceWindow',
//     timezone: 'timezone',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-influxdbcluster-maintenanceschedule.html
//
type CfnInfluxDBClusterPropsMixin_MaintenanceScheduleProperty struct {
	// The preferred maintenance window in format ddd:HH:MM-ddd:HH:MM.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-influxdbcluster-maintenanceschedule.html#cfn-timestream-influxdbcluster-maintenanceschedule-preferredmaintenancewindow
	//
	PreferredMaintenanceWindow *string `field:"optional" json:"preferredMaintenanceWindow" yaml:"preferredMaintenanceWindow"`
	// The IANA timezone identifier for the maintenance schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-influxdbcluster-maintenanceschedule.html#cfn-timestream-influxdbcluster-maintenanceschedule-timezone
	//
	Timezone *string `field:"optional" json:"timezone" yaml:"timezone"`
}

