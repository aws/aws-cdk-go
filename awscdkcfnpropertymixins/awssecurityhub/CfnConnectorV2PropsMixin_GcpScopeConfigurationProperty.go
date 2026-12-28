package awssecurityhub


// The scope configuration for a GCP connector.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const gcpScopeConfigurationProperty: securityhub.CfnConnectorV2PropsMixin.GcpScopeConfigurationProperty = {
//     scopeType: 'scopeType',
//     scopeValues: ['scopeValues'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-gcpscopeconfiguration.html
//
type CfnConnectorV2PropsMixin_GcpScopeConfigurationProperty struct {
	// The scope type for the GCP connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-gcpscopeconfiguration.html#cfn-securityhub-connectorv2-gcpscopeconfiguration-scopetype
	//
	ScopeType *string `field:"optional" json:"scopeType" yaml:"scopeType"`
	// The list of scope values for the GCP connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-gcpscopeconfiguration.html#cfn-securityhub-connectorv2-gcpscopeconfiguration-scopevalues
	//
	ScopeValues *[]*string `field:"optional" json:"scopeValues" yaml:"scopeValues"`
}

