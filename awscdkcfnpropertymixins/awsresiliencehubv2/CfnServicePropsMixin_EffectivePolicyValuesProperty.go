package awsresiliencehubv2


// Effective policy values computed from the associated policy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_resiliencehubv2 as resiliencehubv2 } from '@aws-cdk/cfn-property-mixins';
//   const effectivePolicyValuesProperty: resiliencehubv2.CfnServicePropsMixin.EffectivePolicyValuesProperty = {
//     availabilitySlo: {
//       policyName: 'policyName',
//       value: 123,
//     },
//     multiAzDrApproach: {
//       policyName: 'policyName',
//       value: 'value',
//     },
//     multiAzRpo: {
//       policyName: 'policyName',
//       value: 123,
//     },
//     multiAzRto: {
//       policyName: 'policyName',
//       value: 123,
//     },
//     multiRegionDrApproach: {
//       policyName: 'policyName',
//       value: 'value',
//     },
//     multiRegionRpo: {
//       policyName: 'policyName',
//       value: 123,
//     },
//     multiRegionRto: {
//       policyName: 'policyName',
//       value: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-effectivepolicyvalues.html
//
type CfnServicePropsMixin_EffectivePolicyValuesProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-effectivepolicyvalues.html#cfn-resiliencehubv2-service-effectivepolicyvalues-availabilityslo
	//
	AvailabilitySlo interface{} `field:"optional" json:"availabilitySlo" yaml:"availabilitySlo"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-effectivepolicyvalues.html#cfn-resiliencehubv2-service-effectivepolicyvalues-multiazdrapproach
	//
	MultiAzDrApproach interface{} `field:"optional" json:"multiAzDrApproach" yaml:"multiAzDrApproach"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-effectivepolicyvalues.html#cfn-resiliencehubv2-service-effectivepolicyvalues-multiazrpo
	//
	MultiAzRpo interface{} `field:"optional" json:"multiAzRpo" yaml:"multiAzRpo"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-effectivepolicyvalues.html#cfn-resiliencehubv2-service-effectivepolicyvalues-multiazrto
	//
	MultiAzRto interface{} `field:"optional" json:"multiAzRto" yaml:"multiAzRto"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-effectivepolicyvalues.html#cfn-resiliencehubv2-service-effectivepolicyvalues-multiregiondrapproach
	//
	MultiRegionDrApproach interface{} `field:"optional" json:"multiRegionDrApproach" yaml:"multiRegionDrApproach"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-effectivepolicyvalues.html#cfn-resiliencehubv2-service-effectivepolicyvalues-multiregionrpo
	//
	MultiRegionRpo interface{} `field:"optional" json:"multiRegionRpo" yaml:"multiRegionRpo"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-effectivepolicyvalues.html#cfn-resiliencehubv2-service-effectivepolicyvalues-multiregionrto
	//
	MultiRegionRto interface{} `field:"optional" json:"multiRegionRto" yaml:"multiRegionRto"`
}

