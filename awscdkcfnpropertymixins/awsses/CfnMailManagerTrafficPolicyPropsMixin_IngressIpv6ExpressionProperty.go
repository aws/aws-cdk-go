package awsses


// The union type representing the allowed types for the left hand side of an IPv6 condition.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const ingressIpv6ExpressionProperty: ses.CfnMailManagerTrafficPolicyPropsMixin.IngressIpv6ExpressionProperty = {
//     evaluate: {
//       attribute: 'attribute',
//     },
//     operator: 'operator',
//     values: ['values'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressipv6expression.html
//
type CfnMailManagerTrafficPolicyPropsMixin_IngressIpv6ExpressionProperty struct {
	// The left hand side argument of an IPv6 condition expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressipv6expression.html#cfn-ses-mailmanagertrafficpolicy-ingressipv6expression-evaluate
	//
	Evaluate interface{} `field:"optional" json:"evaluate" yaml:"evaluate"`
	// The matching operator for an IPv6 condition expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressipv6expression.html#cfn-ses-mailmanagertrafficpolicy-ingressipv6expression-operator
	//
	Operator *string `field:"optional" json:"operator" yaml:"operator"`
	// The right hand side argument of an IPv6 condition expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressipv6expression.html#cfn-ses-mailmanagertrafficpolicy-ingressipv6expression-values
	//
	Values *[]*string `field:"optional" json:"values" yaml:"values"`
}

