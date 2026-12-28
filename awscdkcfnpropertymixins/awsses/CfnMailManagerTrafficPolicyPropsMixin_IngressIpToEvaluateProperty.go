package awsses


// The structure for an IP based condition matching on the incoming mail.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const ingressIpToEvaluateProperty: ses.CfnMailManagerTrafficPolicyPropsMixin.IngressIpToEvaluateProperty = {
//     attribute: 'attribute',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressiptoevaluate.html
//
type CfnMailManagerTrafficPolicyPropsMixin_IngressIpToEvaluateProperty struct {
	// An enum type representing the allowed attribute types for an IP condition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressiptoevaluate.html#cfn-ses-mailmanagertrafficpolicy-ingressiptoevaluate-attribute
	//
	Attribute *string `field:"optional" json:"attribute" yaml:"attribute"`
}

