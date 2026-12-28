package awsses


// The structure for a boolean condition matching on the incoming mail.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const ingressBooleanExpressionProperty: ses.CfnMailManagerTrafficPolicyPropsMixin.IngressBooleanExpressionProperty = {
//     evaluate: {
//       analysis: {
//         analyzer: 'analyzer',
//         resultField: 'resultField',
//       },
//       isInAddressList: {
//         addressLists: ['addressLists'],
//         attribute: 'attribute',
//       },
//     },
//     operator: 'operator',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressbooleanexpression.html
//
type CfnMailManagerTrafficPolicyPropsMixin_IngressBooleanExpressionProperty struct {
	// The operand on which to perform a boolean condition operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressbooleanexpression.html#cfn-ses-mailmanagertrafficpolicy-ingressbooleanexpression-evaluate
	//
	Evaluate interface{} `field:"optional" json:"evaluate" yaml:"evaluate"`
	// The matching operator for a boolean condition expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-ingressbooleanexpression.html#cfn-ses-mailmanagertrafficpolicy-ingressbooleanexpression-operator
	//
	Operator *string `field:"optional" json:"operator" yaml:"operator"`
}

