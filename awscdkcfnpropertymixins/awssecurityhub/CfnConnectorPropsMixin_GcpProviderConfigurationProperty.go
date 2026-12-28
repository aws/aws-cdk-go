package awssecurityhub


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const gcpProviderConfigurationProperty: securityhub.CfnConnectorPropsMixin.GcpProviderConfigurationProperty = {
//     awsConfigConnectorArn: 'awsConfigConnectorArn',
//     gcpRegions: ['gcpRegions'],
//     scopeConfiguration: {
//       scopeType: 'scopeType',
//       scopeValues: ['scopeValues'],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpproviderconfiguration.html
//
type CfnConnectorPropsMixin_GcpProviderConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpproviderconfiguration.html#cfn-securityhub-connector-gcpproviderconfiguration-awsconfigconnectorarn
	//
	AwsConfigConnectorArn *string `field:"optional" json:"awsConfigConnectorArn" yaml:"awsConfigConnectorArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpproviderconfiguration.html#cfn-securityhub-connector-gcpproviderconfiguration-gcpregions
	//
	GcpRegions *[]*string `field:"optional" json:"gcpRegions" yaml:"gcpRegions"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpproviderconfiguration.html#cfn-securityhub-connector-gcpproviderconfiguration-scopeconfiguration
	//
	ScopeConfiguration interface{} `field:"optional" json:"scopeConfiguration" yaml:"scopeConfiguration"`
}

