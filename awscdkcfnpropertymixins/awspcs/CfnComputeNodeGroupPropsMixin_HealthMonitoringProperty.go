package awspcs


// Continuous health monitoring of running instances.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   healthMonitoringProperty := &HealthMonitoringProperty{
//   	Mode: jsii.String("mode"),
//   	RepairAction: jsii.String("repairAction"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-computenodegroup-healthmonitoring.html
//
type CfnComputeNodeGroupPropsMixin_HealthMonitoringProperty struct {
	// Whether health monitoring is turned on (STANDARD) or off (NONE).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-computenodegroup-healthmonitoring.html#cfn-pcs-computenodegroup-healthmonitoring-mode
	//
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
	// The action AWS PCS takes on an instance that fails health monitoring.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-computenodegroup-healthmonitoring.html#cfn-pcs-computenodegroup-healthmonitoring-repairaction
	//
	RepairAction *string `field:"optional" json:"repairAction" yaml:"repairAction"`
}

