package awsxray


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_xray as xray } from '@aws-cdk/cfn-property-mixins';
//   const samplingRuleRecordProperty: xray.CfnSamplingRulePropsMixin.SamplingRuleRecordProperty = {
//     createdAt: 'createdAt',
//     modifiedAt: 'modifiedAt',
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-xray-samplingrule-samplingrulerecord.html
//
type CfnSamplingRulePropsMixin_SamplingRuleRecordProperty struct {
	// When the rule was created, in Unix time seconds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-xray-samplingrule-samplingrulerecord.html#cfn-xray-samplingrule-samplingrulerecord-createdat
	//
	CreatedAt *string `field:"optional" json:"createdAt" yaml:"createdAt"`
	// When the rule was modified, in Unix time seconds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-xray-samplingrule-samplingrulerecord.html#cfn-xray-samplingrule-samplingrulerecord-modifiedat
	//
	ModifiedAt *string `field:"optional" json:"modifiedAt" yaml:"modifiedAt"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-xray-samplingrule-samplingrulerecord.html#cfn-xray-samplingrule-samplingrulerecord-samplingrule
	//
	SamplingRule interface{} `field:"optional" json:"samplingRule" yaml:"samplingRule"`
}

