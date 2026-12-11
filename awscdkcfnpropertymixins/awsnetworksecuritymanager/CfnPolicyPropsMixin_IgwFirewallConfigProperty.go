package awsnetworksecuritymanager


// Internet gateway firewall policy settings.
//
// Populated only for IGW_FIREWALL firewall type policies.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   igwFirewallConfigProperty := &IgwFirewallConfigProperty{
//   	DefaultSubnetConnectivity: jsii.String("defaultSubnetConnectivity"),
//   	SubnetConnectivityOverrides: &[]interface{}{
//   		&SubnetConnectivityOverrideProperty{
//   			ConnectivityType: jsii.String("connectivityType"),
//   			Scopes: &[]*string{
//   				jsii.String("scopes"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networksecuritymanager-policy-igwfirewallconfig.html
//
type CfnPolicyPropsMixin_IgwFirewallConfigProperty struct {
	// The default internet connectivity treatment applied to subnets in scope unless a subnet connectivity override applies.
	//
	// Required for IGW_FIREWALL policies.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networksecuritymanager-policy-igwfirewallconfig.html#cfn-networksecuritymanager-policy-igwfirewallconfig-defaultsubnetconnectivity
	//
	DefaultSubnetConnectivity *string `field:"optional" json:"defaultSubnetConnectivity" yaml:"defaultSubnetConnectivity"`
	// An ordered list of subnet connectivity overrides.
	//
	// When a subnet matches more than one override, the first match applies. At most one override per connectivity type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networksecuritymanager-policy-igwfirewallconfig.html#cfn-networksecuritymanager-policy-igwfirewallconfig-subnetconnectivityoverrides
	//
	SubnetConnectivityOverrides interface{} `field:"optional" json:"subnetConnectivityOverrides" yaml:"subnetConnectivityOverrides"`
}

