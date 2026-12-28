package awspcs


// Health checks that AWS PCS runs on the compute node group's instances.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   instanceHealthChecksProperty := &InstanceHealthChecksProperty{
//   	DeepHealthChecks: &DeepHealthChecksProperty{
//   		OnStart: &DeepHealthCheckOnStartProperty{
//   			Profile: jsii.String("profile"),
//
//   			// the properties below are optional
//   			RepairAction: jsii.String("repairAction"),
//   		},
//   	},
//   	HealthMonitoring: &HealthMonitoringProperty{
//   		Mode: jsii.String("mode"),
//
//   		// the properties below are optional
//   		RepairAction: jsii.String("repairAction"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-computenodegroup-instancehealthchecks.html
//
type CfnComputeNodeGroup_InstanceHealthChecksProperty struct {
	// Deep health checks that run at defined points in an instance's lifecycle.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-computenodegroup-instancehealthchecks.html#cfn-pcs-computenodegroup-instancehealthchecks-deephealthchecks
	//
	DeepHealthChecks interface{} `field:"optional" json:"deepHealthChecks" yaml:"deepHealthChecks"`
	// Continuous health monitoring of running instances.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-computenodegroup-instancehealthchecks.html#cfn-pcs-computenodegroup-instancehealthchecks-healthmonitoring
	//
	HealthMonitoring interface{} `field:"optional" json:"healthMonitoring" yaml:"healthMonitoring"`
}

