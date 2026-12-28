package awssecurityhub


// The scope configuration for an Azure connector.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const azureScopeConfigurationProperty: securityhub.CfnConnectorV2PropsMixin.AzureScopeConfigurationProperty = {
//     scopeType: 'scopeType',
//     scopeValues: ['scopeValues'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-azurescopeconfiguration.html
//
type CfnConnectorV2PropsMixin_AzureScopeConfigurationProperty struct {
	// The scope type for the Azure connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-azurescopeconfiguration.html#cfn-securityhub-connectorv2-azurescopeconfiguration-scopetype
	//
	ScopeType *string `field:"optional" json:"scopeType" yaml:"scopeType"`
	// The list of scope values for the Azure connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-azurescopeconfiguration.html#cfn-securityhub-connectorv2-azurescopeconfiguration-scopevalues
	//
	ScopeValues *[]*string `field:"optional" json:"scopeValues" yaml:"scopeValues"`
}

