package awssecurityagent


// The configuration for a self-managed private connection, where you manage your own resource configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityagent as securityagent } from '@aws-cdk/cfn-property-mixins';
//   const selfManagedProperty: securityagent.CfnPrivateConnectionPropsMixin.SelfManagedProperty = {
//     resourceConfigurationId: 'resourceConfigurationId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-privateconnection-selfmanaged.html
//
type CfnPrivateConnectionPropsMixin_SelfManagedProperty struct {
	// The identifier or ARN of the resource configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-privateconnection-selfmanaged.html#cfn-securityagent-privateconnection-selfmanaged-resourceconfigurationid
	//
	ResourceConfigurationId *string `field:"optional" json:"resourceConfigurationId" yaml:"resourceConfigurationId"`
}

