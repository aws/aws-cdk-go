package awsnetworksecuritymanager


// Applies a connectivity treatment other than the policy default to the subnets that the referenced scope selects.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   subnetConnectivityOverrideProperty := &SubnetConnectivityOverrideProperty{
//   	ConnectivityType: jsii.String("connectivityType"),
//   	Scopes: &[]*string{
//   		jsii.String("scopes"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networksecuritymanager-policy-subnetconnectivityoverride.html
//
type CfnPolicyPropsMixin_SubnetConnectivityOverrideProperty struct {
	// The connectivity treatment applied to the subnets that the referenced scope selects.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networksecuritymanager-policy-subnetconnectivityoverride.html#cfn-networksecuritymanager-policy-subnetconnectivityoverride-connectivitytype
	//
	ConnectivityType *string `field:"optional" json:"connectivityType" yaml:"connectivityType"`
	// The ARN of the IGW_FIREWALL_SUBNET_CONNECTIVITY_OVERRIDE scope whose selected subnets receive ConnectivityType.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networksecuritymanager-policy-subnetconnectivityoverride.html#cfn-networksecuritymanager-policy-subnetconnectivityoverride-scopes
	//
	Scopes *[]*string `field:"optional" json:"scopes" yaml:"scopes"`
}

