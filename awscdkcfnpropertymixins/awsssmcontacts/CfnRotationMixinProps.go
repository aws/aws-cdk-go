package awsssmcontacts

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnRotationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmcontacts as ssmcontacts } from '@aws-cdk/cfn-property-mixins';
//   const cfnRotationMixinProps: ssmcontacts.CfnRotationMixinProps = {
//     contactIds: ['contactIds'],
//     name: 'name',
//     recurrence: {
//       dailySettings: ['dailySettings'],
//       monthlySettings: [{
//         dayOfMonth: 123,
//         handOffTime: 'handOffTime',
//       }],
//       numberOfOnCalls: 123,
//       recurrenceMultiplier: 123,
//       shiftCoverages: [{
//         coverageTimes: [{
//           endTime: 'endTime',
//           startTime: 'startTime',
//         }],
//         dayOfWeek: 'dayOfWeek',
//       }],
//       weeklySettings: [{
//         dayOfWeek: 'dayOfWeek',
//         handOffTime: 'handOffTime',
//       }],
//     },
//     startTime: 'startTime',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     timeZoneId: 'timeZoneId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-rotation.html
//
type CfnRotationMixinProps struct {
	// The Amazon Resource Names (ARNs) of the contacts to add to the rotation.
	//
	// > Only the `PERSONAL` contact type is supported. The contact types `ESCALATION` and `ONCALL_SCHEDULE` are not supported for this operation.
	//
	// The order in which you list the contacts is their shift order in the rotation schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-rotation.html#cfn-ssmcontacts-rotation-contactids
	//
	ContactIds *[]*string `field:"optional" json:"contactIds" yaml:"contactIds"`
	// The name for the rotation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-rotation.html#cfn-ssmcontacts-rotation-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Information about the rule that specifies when shift team members rotate.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-rotation.html#cfn-ssmcontacts-rotation-recurrence
	//
	Recurrence interface{} `field:"optional" json:"recurrence" yaml:"recurrence"`
	// The date and time the rotation goes into effect.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-rotation.html#cfn-ssmcontacts-rotation-starttime
	//
	StartTime *string `field:"optional" json:"startTime" yaml:"startTime"`
	// Optional metadata to assign to the rotation.
	//
	// Tags enable you to categorize a resource in different ways, such as by purpose, owner, or environment. For more information, see [Tagging Incident Manager resources](https://docs.aws.amazon.com/incident-manager/latest/userguide/tagging.html) in the *Incident Manager User Guide* .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-rotation.html#cfn-ssmcontacts-rotation-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The time zone to base the rotation’s activity on, in Internet Assigned Numbers Authority (IANA) format.
	//
	// For example: "America/Los_Angeles", "UTC", or "Asia/Seoul". For more information, see the [Time Zone Database](https://docs.aws.amazon.com/https://www.iana.org/time-zones) on the IANA website.
	//
	// > Designators for time zones that don’t support Daylight Savings Time rules, such as Pacific Standard Time (PST), are not supported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-rotation.html#cfn-ssmcontacts-rotation-timezoneid
	//
	TimeZoneId *string `field:"optional" json:"timeZoneId" yaml:"timeZoneId"`
}

