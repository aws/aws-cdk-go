package awssecurityagent


// The configuration for the private connection.
//
// Specify either a service-managed or a self-managed mode.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityagent as securityagent } from '@aws-cdk/cfn-property-mixins';
//   const modeProperty: securityagent.CfnPrivateConnectionPropsMixin.ModeProperty = {
//     selfManaged: {
//       resourceConfigurationId: 'resourceConfigurationId',
//     },
//     serviceManaged: {
//       dnsResolution: 'dnsResolution',
//       hostAddress: 'hostAddress',
//       ipAddressType: 'ipAddressType',
//       ipv4AddressesPerEni: 123,
//       portRanges: ['portRanges'],
//       securityGroupIds: ['securityGroupIds'],
//       subnetIds: ['subnetIds'],
//       vpcId: 'vpcId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-privateconnection-mode.html
//
type CfnPrivateConnectionPropsMixin_ModeProperty struct {
	// The configuration for a self-managed private connection, where you manage your own resource configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-privateconnection-mode.html#cfn-securityagent-privateconnection-mode-selfmanaged
	//
	SelfManaged interface{} `field:"optional" json:"selfManaged" yaml:"selfManaged"`
	// The configuration for a service-managed private connection, where the service manages the resource gateway lifecycle.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-privateconnection-mode.html#cfn-securityagent-privateconnection-mode-servicemanaged
	//
	ServiceManaged interface{} `field:"optional" json:"serviceManaged" yaml:"serviceManaged"`
}

