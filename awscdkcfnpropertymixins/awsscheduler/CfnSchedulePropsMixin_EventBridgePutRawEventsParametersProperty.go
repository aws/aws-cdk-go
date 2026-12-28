package awsscheduler


// EventBridge PutRawEvent predefined target type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scheduler as scheduler } from '@aws-cdk/cfn-property-mixins';
//   const eventBridgePutRawEventsParametersProperty: scheduler.CfnSchedulePropsMixin.EventBridgePutRawEventsParametersProperty = {
//     metadata: {
//       metadataKey: 'metadata',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-eventbridgeputraweventsparameters.html
//
type CfnSchedulePropsMixin_EventBridgePutRawEventsParametersProperty struct {
	// Customer-defined metadata key-value pairs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-eventbridgeputraweventsparameters.html#cfn-scheduler-schedule-eventbridgeputraweventsparameters-metadata
	//
	Metadata interface{} `field:"optional" json:"metadata" yaml:"metadata"`
}

