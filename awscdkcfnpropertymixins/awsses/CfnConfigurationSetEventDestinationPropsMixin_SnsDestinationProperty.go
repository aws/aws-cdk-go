package awsses


// Contains the topic ARN associated with an Amazon Simple Notification Service (Amazon SNS) event destination.
//
// Event destinations, such as Amazon SNS, are associated with configuration sets, which enable you to publish email sending events. For information about using configuration sets, see the [Amazon SES Developer Guide](https://docs.aws.amazon.com/ses/latest/dg/monitor-sending-activity.html) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const snsDestinationProperty: ses.CfnConfigurationSetEventDestinationPropsMixin.SnsDestinationProperty = {
//     topicArn: 'topicArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-configurationseteventdestination-snsdestination.html
//
type CfnConfigurationSetEventDestinationPropsMixin_SnsDestinationProperty struct {
	// The ARN of the Amazon SNS topic for email sending events.
	//
	// You can find the ARN of a topic by using the [ListTopics](https://docs.aws.amazon.com/sns/latest/api/API_ListTopics.html) Amazon SNS operation.
	//
	// For more information about Amazon SNS topics, see the [Amazon SNS Developer Guide](https://docs.aws.amazon.com/sns/latest/dg/CreateTopic.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-configurationseteventdestination-snsdestination.html#cfn-ses-configurationseteventdestination-snsdestination-topicarn
	//
	TopicArn interface{} `field:"optional" json:"topicArn" yaml:"topicArn"`
}

