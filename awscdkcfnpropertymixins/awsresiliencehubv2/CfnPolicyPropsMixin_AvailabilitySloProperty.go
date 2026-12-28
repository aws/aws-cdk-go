package awsresiliencehubv2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_resiliencehubv2 as resiliencehubv2 } from '@aws-cdk/cfn-property-mixins';
//   const availabilitySloProperty: resiliencehubv2.CfnPolicyPropsMixin.AvailabilitySloProperty = {
//     target: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-policy-availabilityslo.html
//
type CfnPolicyPropsMixin_AvailabilitySloProperty struct {
	// Availability target percentage.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-policy-availabilityslo.html#cfn-resiliencehubv2-policy-availabilityslo-target
	//
	Target *float64 `field:"optional" json:"target" yaml:"target"`
}

