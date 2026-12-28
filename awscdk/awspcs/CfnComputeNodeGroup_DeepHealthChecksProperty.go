package awspcs


// Deep health checks that run at defined points in an instance's lifecycle.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   deepHealthChecksProperty := &DeepHealthChecksProperty{
//   	OnStart: &DeepHealthCheckOnStartProperty{
//   		Profile: jsii.String("profile"),
//
//   		// the properties below are optional
//   		RepairAction: jsii.String("repairAction"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-computenodegroup-deephealthchecks.html
//
type CfnComputeNodeGroup_DeepHealthChecksProperty struct {
	// The deep health check that runs when an instance starts.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-computenodegroup-deephealthchecks.html#cfn-pcs-computenodegroup-deephealthchecks-onstart
	//
	OnStart interface{} `field:"required" json:"onStart" yaml:"onStart"`
}

