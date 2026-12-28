package awsssmcontacts

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnContactPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmcontacts as ssmcontacts } from '@aws-cdk/cfn-property-mixins';
//   const cfnContactMixinProps: ssmcontacts.CfnContactMixinProps = {
//     alias: 'alias',
//     displayName: 'displayName',
//     plan: [{
//       durationInMinutes: 123,
//       rotationIds: ['rotationIds'],
//       targets: [{
//         channelTargetInfo: {
//           channelId: 'channelId',
//           retryIntervalInMinutes: 123,
//         },
//         contactTargetInfo: {
//           contactId: 'contactId',
//           isEssential: false,
//         },
//       }],
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-contact.html
//
type CfnContactMixinProps struct {
	// The unique and identifiable alias of the contact or escalation plan.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-contact.html#cfn-ssmcontacts-contact-alias
	//
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// The full name of the contact or escalation plan.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-contact.html#cfn-ssmcontacts-contact-displayname
	//
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// A list of stages.
	//
	// A contact has an engagement plan with stages that contact specified contact channels. An escalation plan uses stages that contact specified contacts.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-contact.html#cfn-ssmcontacts-contact-plan
	//
	Plan interface{} `field:"optional" json:"plan" yaml:"plan"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-contact.html#cfn-ssmcontacts-contact-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The type of contact.
	//
	// - `PERSONAL` : A single, individual contact.
	// - `ESCALATION` : An escalation plan.
	// - `ONCALL_SCHEDULE` : An on-call schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-contact.html#cfn-ssmcontacts-contact-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

