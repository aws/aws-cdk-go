package awsssmcontacts


// Properties for CfnPlanPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmcontacts as ssmcontacts } from '@aws-cdk/cfn-property-mixins';
//   const cfnPlanMixinProps: ssmcontacts.CfnPlanMixinProps = {
//     contactId: 'contactId',
//     rotationIds: ['rotationIds'],
//     stages: [{
//       durationInMinutes: 123,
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-plan.html
//
type CfnPlanMixinProps struct {
	// The Amazon Resource Name (ARN) of the contact.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-plan.html#cfn-ssmcontacts-plan-contactid
	//
	ContactId *string `field:"optional" json:"contactId" yaml:"contactId"`
	// The Amazon Resource Names (ARNs) of the on-call rotations associated with the plan.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-plan.html#cfn-ssmcontacts-plan-rotationids
	//
	RotationIds *[]*string `field:"optional" json:"rotationIds" yaml:"rotationIds"`
	// A list of stages that the escalation plan or engagement plan uses to engage contacts and contact methods.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmcontacts-plan.html#cfn-ssmcontacts-plan-stages
	//
	Stages interface{} `field:"optional" json:"stages" yaml:"stages"`
}

