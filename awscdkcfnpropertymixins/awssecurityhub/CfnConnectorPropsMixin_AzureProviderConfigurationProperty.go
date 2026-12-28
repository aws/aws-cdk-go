package awssecurityhub


// The configuration for connecting to an Azure environment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const azureProviderConfigurationProperty: securityhub.CfnConnectorPropsMixin.AzureProviderConfigurationProperty = {
//     awsConfigConnectorArn: 'awsConfigConnectorArn',
//     azureRegions: ['azureRegions'],
//     scopeConfiguration: {
//       scopeType: 'scopeType',
//       scopeValues: ['scopeValues'],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-azureproviderconfiguration.html
//
type CfnConnectorPropsMixin_AzureProviderConfigurationProperty struct {
	// The ARN of the multi-cloud configuration connector used to establish the connection to Azure.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-azureproviderconfiguration.html#cfn-securityhub-connector-azureproviderconfiguration-awsconfigconnectorarn
	//
	AwsConfigConnectorArn *string `field:"optional" json:"awsConfigConnectorArn" yaml:"awsConfigConnectorArn"`
	// The list of Azure regions to monitor.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-azureproviderconfiguration.html#cfn-securityhub-connector-azureproviderconfiguration-azureregions
	//
	AzureRegions *[]*string `field:"optional" json:"azureRegions" yaml:"azureRegions"`
	// The scope configuration for an Azure connector, defining the tenant or subscription scope.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-azureproviderconfiguration.html#cfn-securityhub-connector-azureproviderconfiguration-scopeconfiguration
	//
	ScopeConfiguration interface{} `field:"optional" json:"scopeConfiguration" yaml:"scopeConfiguration"`
}

