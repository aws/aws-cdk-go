package awstimestream


// Details on SNS that are required to send the notification.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_timestream as timestream } from '@aws-cdk/cfn-property-mixins';
//   const snsConfigurationProperty: timestream.CfnScheduledQueryPropsMixin.SnsConfigurationProperty = {
//     topicArn: 'topicArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-scheduledquery-snsconfiguration.html
//
type CfnScheduledQueryPropsMixin_SnsConfigurationProperty struct {
	// SNS topic ARN that the scheduled query status notifications will be sent to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-scheduledquery-snsconfiguration.html#cfn-timestream-scheduledquery-snsconfiguration-topicarn
	//
	TopicArn interface{} `field:"optional" json:"topicArn" yaml:"topicArn"`
}

