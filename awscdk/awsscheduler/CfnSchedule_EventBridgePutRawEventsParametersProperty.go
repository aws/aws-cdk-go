package awsscheduler


// EventBridge PutRawEvent predefined target type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   eventBridgePutRawEventsParametersProperty := &EventBridgePutRawEventsParametersProperty{
//   	Metadata: map[string]*string{
//   		"metadataKey": jsii.String("metadata"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-eventbridgeputraweventsparameters.html
//
type CfnSchedule_EventBridgePutRawEventsParametersProperty struct {
	// Customer-defined metadata key-value pairs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-eventbridgeputraweventsparameters.html#cfn-scheduler-schedule-eventbridgeputraweventsparameters-metadata
	//
	Metadata interface{} `field:"optional" json:"metadata" yaml:"metadata"`
}

