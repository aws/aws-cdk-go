package awsses


// The email traffic filtering conditions which are contained in a traffic policy resource.
//
// > This data type is a UNION, so only one of the following members can be specified when used or returned.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const policyConditionProperty: ses.CfnMailManagerTrafficPolicyPropsMixin.PolicyConditionProperty = {
//     booleanExpression: {
//       evaluate: {
//         analysis: {
//           analyzer: 'analyzer',
//           resultField: 'resultField',
//         },
//         isInAddressList: {
//           addressLists: ['addressLists'],
//           attribute: 'attribute',
//         },
//       },
//       operator: 'operator',
//     },
//     ipExpression: {
//       evaluate: {
//         attribute: 'attribute',
//       },
//       operator: 'operator',
//       values: ['values'],
//     },
//     ipv6Expression: {
//       evaluate: {
//         attribute: 'attribute',
//       },
//       operator: 'operator',
//       values: ['values'],
//     },
//     stringExpression: {
//       evaluate: {
//         analysis: {
//           analyzer: 'analyzer',
//           resultField: 'resultField',
//         },
//         attribute: 'attribute',
//       },
//       operator: 'operator',
//       values: ['values'],
//     },
//     tlsExpression: {
//       evaluate: {
//         attribute: 'attribute',
//       },
//       operator: 'operator',
//       value: 'value',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-policycondition.html
//
type CfnMailManagerTrafficPolicyPropsMixin_PolicyConditionProperty struct {
	// This represents a boolean type condition matching on the incoming mail.
	//
	// It performs the boolean operation configured in 'Operator' and evaluates the 'Protocol' object against the 'Value'.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-policycondition.html#cfn-ses-mailmanagertrafficpolicy-policycondition-booleanexpression
	//
	BooleanExpression interface{} `field:"optional" json:"booleanExpression" yaml:"booleanExpression"`
	// This represents an IP based condition matching on the incoming mail.
	//
	// It performs the operation configured in 'Operator' and evaluates the 'Protocol' object against the 'Value'.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-policycondition.html#cfn-ses-mailmanagertrafficpolicy-policycondition-ipexpression
	//
	IpExpression interface{} `field:"optional" json:"ipExpression" yaml:"ipExpression"`
	// This represents an IPv6 based condition matching on the incoming mail.
	//
	// It performs the operation configured in 'Operator' and evaluates the 'Protocol' object against the 'Value'.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-policycondition.html#cfn-ses-mailmanagertrafficpolicy-policycondition-ipv6expression
	//
	Ipv6Expression interface{} `field:"optional" json:"ipv6Expression" yaml:"ipv6Expression"`
	// This represents a string based condition matching on the incoming mail.
	//
	// It performs the string operation configured in 'Operator' and evaluates the 'Protocol' object against the 'Value'.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-policycondition.html#cfn-ses-mailmanagertrafficpolicy-policycondition-stringexpression
	//
	StringExpression interface{} `field:"optional" json:"stringExpression" yaml:"stringExpression"`
	// This represents a TLS based condition matching on the incoming mail.
	//
	// It performs the operation configured in 'Operator' and evaluates the 'Protocol' object against the 'Value'.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-policycondition.html#cfn-ses-mailmanagertrafficpolicy-policycondition-tlsexpression
	//
	TlsExpression interface{} `field:"optional" json:"tlsExpression" yaml:"tlsExpression"`
}

