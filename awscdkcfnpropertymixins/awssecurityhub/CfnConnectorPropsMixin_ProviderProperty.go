package awssecurityhub


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const providerProperty: securityhub.CfnConnectorPropsMixin.ProviderProperty = {
//     azure: {
//       awsConfigConnectorArn: 'awsConfigConnectorArn',
//       azureRegions: ['azureRegions'],
//       scopeConfiguration: {
//         scopeType: 'scopeType',
//         scopeValues: ['scopeValues'],
//       },
//     },
//     gcp: {
//       awsConfigConnectorArn: 'awsConfigConnectorArn',
//       gcpRegions: ['gcpRegions'],
//       scopeConfiguration: {
//         scopeType: 'scopeType',
//         scopeValues: ['scopeValues'],
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-provider.html
//
type CfnConnectorPropsMixin_ProviderProperty struct {
	// The configuration for connecting to an Azure environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-provider.html#cfn-securityhub-connector-provider-azure
	//
	Azure interface{} `field:"optional" json:"azure" yaml:"azure"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-provider.html#cfn-securityhub-connector-provider-gcp
	//
	Gcp interface{} `field:"optional" json:"gcp" yaml:"gcp"`
}

