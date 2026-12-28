package awsses


// The conditional expression used to evaluate an email for determining if a rule action should be taken.
//
// > This data type is a UNION, so only one of the following members can be specified when used or returned.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const ruleConditionProperty: ses.CfnMailManagerRuleSetPropsMixin.RuleConditionProperty = {
//     booleanExpression: {
//       evaluate: {
//         analysis: {
//           analyzer: 'analyzer',
//           resultField: 'resultField',
//         },
//         attribute: 'attribute',
//         isInAddressList: {
//           addressLists: ['addressLists'],
//           attribute: 'attribute',
//         },
//       },
//       operator: 'operator',
//     },
//     dmarcExpression: {
//       operator: 'operator',
//       values: ['values'],
//     },
//     ipExpression: {
//       evaluate: {
//         attribute: 'attribute',
//       },
//       operator: 'operator',
//       values: ['values'],
//     },
//     numberExpression: {
//       evaluate: {
//         attribute: 'attribute',
//       },
//       operator: 'operator',
//       value: 123,
//     },
//     stringExpression: {
//       evaluate: {
//         analysis: {
//           analyzer: 'analyzer',
//           resultField: 'resultField',
//         },
//         attribute: 'attribute',
//         clientCertificateAttribute: 'clientCertificateAttribute',
//         mimeHeaderAttribute: 'mimeHeaderAttribute',
//       },
//       operator: 'operator',
//       values: ['values'],
//     },
//     verdictExpression: {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulecondition.html
//
type CfnMailManagerRuleSetPropsMixin_RuleConditionProperty struct {
	// The condition applies to a boolean expression passed in this field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulecondition.html#cfn-ses-mailmanagerruleset-rulecondition-booleanexpression
	//
	BooleanExpression interface{} `field:"optional" json:"booleanExpression" yaml:"booleanExpression"`
	// The condition applies to a DMARC policy expression passed in this field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulecondition.html#cfn-ses-mailmanagerruleset-rulecondition-dmarcexpression
	//
	DmarcExpression interface{} `field:"optional" json:"dmarcExpression" yaml:"dmarcExpression"`
	// The condition applies to an IP address expression passed in this field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulecondition.html#cfn-ses-mailmanagerruleset-rulecondition-ipexpression
	//
	IpExpression interface{} `field:"optional" json:"ipExpression" yaml:"ipExpression"`
	// The condition applies to a number expression passed in this field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulecondition.html#cfn-ses-mailmanagerruleset-rulecondition-numberexpression
	//
	NumberExpression interface{} `field:"optional" json:"numberExpression" yaml:"numberExpression"`
	// The condition applies to a string expression passed in this field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulecondition.html#cfn-ses-mailmanagerruleset-rulecondition-stringexpression
	//
	StringExpression interface{} `field:"optional" json:"stringExpression" yaml:"stringExpression"`
	// The condition applies to a verdict expression passed in this field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulecondition.html#cfn-ses-mailmanagerruleset-rulecondition-verdictexpression
	//
	VerdictExpression interface{} `field:"optional" json:"verdictExpression" yaml:"verdictExpression"`
}

