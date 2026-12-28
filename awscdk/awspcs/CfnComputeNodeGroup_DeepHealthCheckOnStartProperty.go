package awspcs


// The deep health check that runs when an instance starts.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   deepHealthCheckOnStartProperty := &DeepHealthCheckOnStartProperty{
//   	Profile: jsii.String("profile"),
//
//   	// the properties below are optional
//   	RepairAction: jsii.String("repairAction"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-computenodegroup-deephealthcheckonstart.html
//
type CfnComputeNodeGroup_DeepHealthCheckOnStartProperty struct {
	// The depth of the deep health check (NONE, QUICK, MEDIUM or LONG).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-computenodegroup-deephealthcheckonstart.html#cfn-pcs-computenodegroup-deephealthcheckonstart-profile
	//
	Profile *string `field:"required" json:"profile" yaml:"profile"`
	// The action AWS PCS takes on an instance that fails the deep health check.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-computenodegroup-deephealthcheckonstart.html#cfn-pcs-computenodegroup-deephealthcheckonstart-repairaction
	//
	RepairAction *string `field:"optional" json:"repairAction" yaml:"repairAction"`
}

