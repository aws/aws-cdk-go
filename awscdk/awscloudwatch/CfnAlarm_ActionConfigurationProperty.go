package awscloudwatch


// Settings that change the content of the notifications and events that the alarm sends when its state changes.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   actionConfigurationProperty := &ActionConfigurationProperty{
//   	AlarmTagsPropagation: &AlarmTagsPropagationProperty{
//   		Enabled: jsii.Boolean(false),
//
//   		// the properties below are optional
//   		ExcludedTagKeys: &[]*string{
//   			jsii.String("excludedTagKeys"),
//   		},
//   		IncludedTagKeys: &[]*string{
//   			jsii.String("includedTagKeys"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alarm-actionconfiguration.html
//
type CfnAlarm_ActionConfigurationProperty struct {
	// Includes the alarm's tags in the notifications that the alarm sends to SNS topics and LAMlong functions.
	//
	// The tags are also included in the alarm's state-change events in EVlong. Other types of alarm actions don't receive the tags.
	//  By default, the alarm's tags aren't included.
	//  Use this to route or filter notifications and events by tag, such as by team or environment. You can also use it to read the alarm's tags without looking them up separately.
	//  To limit which tags are included, specify either ``IncludedTagKeys`` or ``ExcludedTagKeys``. You can't specify both. If you specify neither, all of the alarm's tags are included. This includes tags that you add to the alarm later.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alarm-actionconfiguration.html#cfn-cloudwatch-alarm-actionconfiguration-alarmtagspropagation
	//
	AlarmTagsPropagation interface{} `field:"optional" json:"alarmTagsPropagation" yaml:"alarmTagsPropagation"`
}

