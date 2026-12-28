package awssecurityhub


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const gcpScopeConfigurationProperty: securityhub.CfnConnectorPropsMixin.GcpScopeConfigurationProperty = {
//     scopeType: 'scopeType',
//     scopeValues: ['scopeValues'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpscopeconfiguration.html
//
type CfnConnectorPropsMixin_GcpScopeConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpscopeconfiguration.html#cfn-securityhub-connector-gcpscopeconfiguration-scopetype
	//
	ScopeType *string `field:"optional" json:"scopeType" yaml:"scopeType"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpscopeconfiguration.html#cfn-securityhub-connector-gcpscopeconfiguration-scopevalues
	//
	ScopeValues *[]*string `field:"optional" json:"scopeValues" yaml:"scopeValues"`
}

