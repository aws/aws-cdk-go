package awssecurityhub


// The configuration settings required to establish an integration between AWS Security Hub and GCP.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const gcpProviderConfigurationProperty: securityhub.CfnConnectorV2PropsMixin.GcpProviderConfigurationProperty = {
//     awsConfigConnectorArn: 'awsConfigConnectorArn',
//     gcpRegions: ['gcpRegions'],
//     scopeConfiguration: {
//       scopeType: 'scopeType',
//       scopeValues: ['scopeValues'],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-gcpproviderconfiguration.html
//
type CfnConnectorV2PropsMixin_GcpProviderConfigurationProperty struct {
	// The ARN of the AWS Config connector used for the GCP integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-gcpproviderconfiguration.html#cfn-securityhub-connectorv2-gcpproviderconfiguration-awsconfigconnectorarn
	//
	AwsConfigConnectorArn *string `field:"optional" json:"awsConfigConnectorArn" yaml:"awsConfigConnectorArn"`
	// The list of GCP regions to include in the connector scope.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-gcpproviderconfiguration.html#cfn-securityhub-connectorv2-gcpproviderconfiguration-gcpregions
	//
	GcpRegions *[]*string `field:"optional" json:"gcpRegions" yaml:"gcpRegions"`
	// The scope configuration for a GCP connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-gcpproviderconfiguration.html#cfn-securityhub-connectorv2-gcpproviderconfiguration-scopeconfiguration
	//
	ScopeConfiguration interface{} `field:"optional" json:"scopeConfiguration" yaml:"scopeConfiguration"`
}

