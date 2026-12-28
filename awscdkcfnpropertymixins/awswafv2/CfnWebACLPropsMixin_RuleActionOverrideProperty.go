package awswafv2


// Action setting to use in the place of a rule action that is configured inside the rule group.
//
// You specify one override for each rule whose action you want to change.
//
// You can use overrides for testing, for example you can override all of rule actions to `Count` and then monitor the resulting count metrics to understand how the rule group would handle your web traffic. You can also permanently override some or all actions, to modify how the rule group manages your web traffic.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const ruleActionOverrideProperty: wafv2.CfnWebACLPropsMixin.RuleActionOverrideProperty = {
//     actionToUse: {
//       allow: {
//         customRequestHandling: {
//           insertHeaders: [{
//             name: 'name',
//             value: 'value',
//           }],
//         },
//       },
//       block: {
//         customResponse: {
//           customResponseBodyKey: 'customResponseBodyKey',
//           responseCode: 123,
//           responseHeaders: [{
//             name: 'name',
//             value: 'value',
//           }],
//         },
//       },
//       captcha: {
//         customRequestHandling: {
//           insertHeaders: [{
//             name: 'name',
//             value: 'value',
//           }],
//         },
//       },
//       challenge: {
//         customRequestHandling: {
//           insertHeaders: [{
//             name: 'name',
//             value: 'value',
//           }],
//         },
//       },
//       count: {
//         customRequestHandling: {
//           insertHeaders: [{
//             name: 'name',
//             value: 'value',
//           }],
//         },
//       },
//       monetize: {
//         priceMultiplier: 'priceMultiplier',
//       },
//     },
//     name: 'name',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-ruleactionoverride.html
//
type CfnWebACLPropsMixin_RuleActionOverrideProperty struct {
	// The override action to use, in place of the configured action of the rule in the rule group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-ruleactionoverride.html#cfn-wafv2-webacl-ruleactionoverride-actiontouse
	//
	ActionToUse interface{} `field:"optional" json:"actionToUse" yaml:"actionToUse"`
	// The name of the rule to override.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-ruleactionoverride.html#cfn-wafv2-webacl-ruleactionoverride-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
}

