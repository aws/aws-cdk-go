package awssecurityagent

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnPrivateConnectionPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityagent as securityagent } from '@aws-cdk/cfn-property-mixins';
//   const cfnPrivateConnectionMixinProps: securityagent.CfnPrivateConnectionMixinProps = {
//     certificate: 'certificate',
//     mode: {
//       selfManaged: {
//         resourceConfigurationId: 'resourceConfigurationId',
//       },
//       serviceManaged: {
//         dnsResolution: 'dnsResolution',
//         hostAddress: 'hostAddress',
//         ipAddressType: 'ipAddressType',
//         ipv4AddressesPerEni: 123,
//         portRanges: ['portRanges'],
//         securityGroupIds: ['securityGroupIds'],
//         subnetIds: ['subnetIds'],
//         vpcId: 'vpcId',
//       },
//     },
//     privateConnectionName: 'privateConnectionName',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-privateconnection.html
//
type CfnPrivateConnectionMixinProps struct {
	// The PEM-encoded certificate chain for the private connection.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-privateconnection.html#cfn-securityagent-privateconnection-certificate
	//
	Certificate *string `field:"optional" json:"certificate" yaml:"certificate"`
	// The configuration for the private connection.
	//
	// Specify either a service-managed or a self-managed mode.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-privateconnection.html#cfn-securityagent-privateconnection-mode
	//
	Mode interface{} `field:"optional" json:"mode" yaml:"mode"`
	// A unique name for the private connection within your account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-privateconnection.html#cfn-securityagent-privateconnection-privateconnectionname
	//
	PrivateConnectionName *string `field:"optional" json:"privateConnectionName" yaml:"privateConnectionName"`
	// The tags attached to the private connection.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-privateconnection.html#cfn-securityagent-privateconnection-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

