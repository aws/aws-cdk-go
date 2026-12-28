package awsxray

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnSamplingRulePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_xray as xray } from '@aws-cdk/cfn-property-mixins';
//   const cfnSamplingRuleMixinProps: xray.CfnSamplingRuleMixinProps = {
//     ruleName: 'ruleName',
//     samplingRule: {
//       attributes: {
//         attributesKey: 'attributes',
//       },
//       fixedRate: 123,
//       host: 'host',
//       httpMethod: 'httpMethod',
//       priority: 123,
//       reservoirSize: 123,
//       resourceArn: 'resourceArn',
//       ruleArn: 'ruleArn',
//       ruleName: 'ruleName',
//       samplingRateBoost: {
//         cooldownWindowMinutes: 123,
//         maxRate: 123,
//       },
//       serviceName: 'serviceName',
//       serviceType: 'serviceType',
//       urlPath: 'urlPath',
//       version: 123,
//     },
//     samplingRuleRecord: {
//       createdAt: 'createdAt',
//       modifiedAt: 'modifiedAt',
//       samplingRule: {
//         attributes: {
//           attributesKey: 'attributes',
//         },
//         fixedRate: 123,
//         host: 'host',
//         httpMethod: 'httpMethod',
//         priority: 123,
//         reservoirSize: 123,
//         resourceArn: 'resourceArn',
//         ruleArn: 'ruleArn',
//         ruleName: 'ruleName',
//         samplingRateBoost: {
//           cooldownWindowMinutes: 123,
//           maxRate: 123,
//         },
//         serviceName: 'serviceName',
//         serviceType: 'serviceType',
//         urlPath: 'urlPath',
//         version: 123,
//       },
//     },
//     samplingRuleUpdate: {
//       attributes: {
//         attributesKey: 'attributes',
//       },
//       fixedRate: 123,
//       host: 'host',
//       httpMethod: 'httpMethod',
//       priority: 123,
//       reservoirSize: 123,
//       resourceArn: 'resourceArn',
//       ruleArn: 'ruleArn',
//       ruleName: 'ruleName',
//       samplingRateBoost: {
//         cooldownWindowMinutes: 123,
//         maxRate: 123,
//       },
//       serviceName: 'serviceName',
//       serviceType: 'serviceType',
//       urlPath: 'urlPath',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-xray-samplingrule.html
//
type CfnSamplingRuleMixinProps struct {
	// The ARN of the sampling rule.
	//
	// Specify a rule by either name or ARN, but not both.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-xray-samplingrule.html#cfn-xray-samplingrule-rulename
	//
	// Deprecated: this property has been deprecated.
	RuleName *string `field:"optional" json:"ruleName" yaml:"ruleName"`
	// The sampling rule to be created or updated.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-xray-samplingrule.html#cfn-xray-samplingrule-samplingrule
	//
	SamplingRule interface{} `field:"optional" json:"samplingRule" yaml:"samplingRule"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-xray-samplingrule.html#cfn-xray-samplingrule-samplingrulerecord
	//
	// Deprecated: this property has been deprecated.
	SamplingRuleRecord interface{} `field:"optional" json:"samplingRuleRecord" yaml:"samplingRuleRecord"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-xray-samplingrule.html#cfn-xray-samplingrule-samplingruleupdate
	//
	// Deprecated: this property has been deprecated.
	SamplingRuleUpdate interface{} `field:"optional" json:"samplingRuleUpdate" yaml:"samplingRuleUpdate"`
	// An array of key-value pairs to apply to this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-xray-samplingrule.html#cfn-xray-samplingrule-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

