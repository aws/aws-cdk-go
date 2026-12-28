package awscloudwatch


// Includes the alarm's tags in the notifications that the alarm sends to SNS topics and LAMlong functions.
//
// The tags are also included in the alarm's state-change events in EVlong. Other types of alarm actions don't receive the tags.
//  By default, the alarm's tags aren't included.
//  Use this to route or filter notifications and events by tag, such as by team or environment. You can also use it to read the alarm's tags without looking them up separately.
//  To limit which tags are included, specify either ``IncludedTagKeys`` or ``ExcludedTagKeys``. You can't specify both. If you specify neither, all of the alarm's tags are included. This includes tags that you add to the alarm later.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   alarmTagsPropagationProperty := &AlarmTagsPropagationProperty{
//   	Enabled: jsii.Boolean(false),
//
//   	// the properties below are optional
//   	ExcludedTagKeys: &[]*string{
//   		jsii.String("excludedTagKeys"),
//   	},
//   	IncludedTagKeys: &[]*string{
//   		jsii.String("includedTagKeys"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alarm-alarmtagspropagation.html
//
type CfnAlarm_AlarmTagsPropagationProperty struct {
	// Set to ``true`` to include the alarm's tags.
	//
	// Set to ``false`` to stop including them.
	//  When this is ``true``, you must have the ``cloudwatch:ListTagsForResource`` permission on the alarm to create or update it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alarm-alarmtagspropagation.html#cfn-cloudwatch-alarm-alarmtagspropagation-enabled
	//
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
	// The tag keys to exclude.
	//
	// All of the alarm's tags except those with these keys are included.
	//  You can specify 1 to 50 tag keys. Each tag key must be 1 to 128 characters long.
	//  You can't specify both ``IncludedTagKeys`` and ``ExcludedTagKeys``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alarm-alarmtagspropagation.html#cfn-cloudwatch-alarm-alarmtagspropagation-excludedtagkeys
	//
	ExcludedTagKeys *[]*string `field:"optional" json:"excludedTagKeys" yaml:"excludedTagKeys"`
	// The tag keys to include.
	//
	// Only the alarm's tags with these keys are included.
	//  You can specify 1 to 50 tag keys. Each tag key must be 1 to 128 characters long.
	//  You can't specify both ``IncludedTagKeys`` and ``ExcludedTagKeys``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alarm-alarmtagspropagation.html#cfn-cloudwatch-alarm-alarmtagspropagation-includedtagkeys
	//
	IncludedTagKeys *[]*string `field:"optional" json:"includedTagKeys" yaml:"includedTagKeys"`
}

