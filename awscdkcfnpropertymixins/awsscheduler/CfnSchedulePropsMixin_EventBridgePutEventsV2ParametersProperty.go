package awsscheduler


// EventBridge PutEvent V2 predefined target type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scheduler as scheduler } from '@aws-cdk/cfn-property-mixins';
//   const eventBridgePutEventsV2ParametersProperty: scheduler.CfnSchedulePropsMixin.EventBridgePutEventsV2ParametersProperty = {
//     detailType: 'detailType',
//     source: 'source',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-eventbridgeputeventsv2parameters.html
//
type CfnSchedulePropsMixin_EventBridgePutEventsV2ParametersProperty struct {
	// Free-form string, with a maximum of 128 characters, used to decide what fields to expect in the event detail.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-eventbridgeputeventsv2parameters.html#cfn-scheduler-schedule-eventbridgeputeventsv2parameters-detailtype
	//
	DetailType *string `field:"optional" json:"detailType" yaml:"detailType"`
	// The source of the event.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-eventbridgeputeventsv2parameters.html#cfn-scheduler-schedule-eventbridgeputeventsv2parameters-source
	//
	Source *string `field:"optional" json:"source" yaml:"source"`
}

