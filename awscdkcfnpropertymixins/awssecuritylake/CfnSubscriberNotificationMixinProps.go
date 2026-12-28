package awssecuritylake


// Properties for CfnSubscriberNotificationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securitylake as securitylake } from '@aws-cdk/cfn-property-mixins';
//
//   declare const sqsNotificationConfiguration: any;
//   const cfnSubscriberNotificationMixinProps: securitylake.CfnSubscriberNotificationMixinProps = {
//     notificationConfiguration: {
//       httpsNotificationConfiguration: {
//         authorizationApiKeyName: 'authorizationApiKeyName',
//         authorizationApiKeyValue: 'authorizationApiKeyValue',
//         endpoint: 'endpoint',
//         httpMethod: 'httpMethod',
//         targetRoleArn: 'targetRoleArn',
//       },
//       sqsNotificationConfiguration: sqsNotificationConfiguration,
//     },
//     subscriberArn: 'subscriberArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securitylake-subscribernotification.html
//
type CfnSubscriberNotificationMixinProps struct {
	// Specify the configurations you want to use for subscriber notification.
	//
	// The subscriber is notified when new data is written to the data lake for sources that the subscriber consumes in Security Lake .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securitylake-subscribernotification.html#cfn-securitylake-subscribernotification-notificationconfiguration
	//
	NotificationConfiguration interface{} `field:"optional" json:"notificationConfiguration" yaml:"notificationConfiguration"`
	// The Amazon Resource Name (ARN) of the Security Lake subscriber.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securitylake-subscribernotification.html#cfn-securitylake-subscribernotification-subscriberarn
	//
	SubscriberArn *string `field:"optional" json:"subscriberArn" yaml:"subscriberArn"`
}

