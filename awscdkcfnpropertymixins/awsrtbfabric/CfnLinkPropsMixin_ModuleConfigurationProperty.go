package awsrtbfabric


// Describes the configuration of a module.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const moduleConfigurationProperty: rtbfabric.CfnLinkPropsMixin.ModuleConfigurationProperty = {
//     dependsOn: ['dependsOn'],
//     moduleParameters: {
//       noBid: {
//         passThroughPercentage: 123,
//         reason: 'reason',
//         reasonCode: 123,
//       },
//       openRtbAttribute: {
//         action: {
//           headerTag: {
//             name: 'name',
//             value: 'value',
//           },
//           noBid: {
//             noBidReasonCode: 123,
//           },
//         },
//         filterConfiguration: [{
//           criteria: [{
//             path: 'path',
//             values: ['values'],
//           }],
//         }],
//         filterType: 'filterType',
//         holdbackPercentage: 123,
//       },
//     },
//     name: 'name',
//     version: 'version',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-moduleconfiguration.html
//
type CfnLinkPropsMixin_ModuleConfigurationProperty struct {
	// The dependencies of the module.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-moduleconfiguration.html#cfn-rtbfabric-link-moduleconfiguration-dependson
	//
	DependsOn *[]*string `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Describes the parameters of a module.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-moduleconfiguration.html#cfn-rtbfabric-link-moduleconfiguration-moduleparameters
	//
	ModuleParameters interface{} `field:"optional" json:"moduleParameters" yaml:"moduleParameters"`
	// The name of the module.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-moduleconfiguration.html#cfn-rtbfabric-link-moduleconfiguration-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The version of the module.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-moduleconfiguration.html#cfn-rtbfabric-link-moduleconfiguration-version
	//
	Version *string `field:"optional" json:"version" yaml:"version"`
}

