package awsec2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   vpcPeeringConnectionOptionsProperty := &VpcPeeringConnectionOptionsProperty{
//   	AllowDnsResolutionFromRemoteVpc: jsii.Boolean(false),
//   	AllowMultipathResilience: jsii.Boolean(false),
//   	MultipathResilienceMode: jsii.String("multipathResilienceMode"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ec2-vpcpeeringconnection-vpcpeeringconnectionoptions.html
//
type CfnVPCPeeringConnectionPropsMixin_VpcPeeringConnectionOptionsProperty struct {
	// If true, enables a local VPC to resolve public DNS hostnames to private IP addresses when queried from instances in the peer VPC.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ec2-vpcpeeringconnection-vpcpeeringconnectionoptions.html#cfn-ec2-vpcpeeringconnection-vpcpeeringconnectionoptions-allowdnsresolutionfromremotevpc
	//
	AllowDnsResolutionFromRemoteVpc interface{} `field:"optional" json:"allowDnsResolutionFromRemoteVpc" yaml:"allowDnsResolutionFromRemoteVpc"`
	// If true, allows multipath resilience on this side of the peering connection.
	//
	// Multipath resilience is enabled only when both the requester and accepter sides allow it; MultipathResilienceStatus reports the result.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ec2-vpcpeeringconnection-vpcpeeringconnectionoptions.html#cfn-ec2-vpcpeeringconnection-vpcpeeringconnectionoptions-allowmultipathresilience
	//
	AllowMultipathResilience interface{} `field:"optional" json:"allowMultipathResilience" yaml:"allowMultipathResilience"`
	// The mode of multipath resilience on the peering connection.
	//
	// Applies when AllowMultipathResilience is true.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ec2-vpcpeeringconnection-vpcpeeringconnectionoptions.html#cfn-ec2-vpcpeeringconnection-vpcpeeringconnectionoptions-multipathresiliencemode
	//
	MultipathResilienceMode *string `field:"optional" json:"multipathResilienceMode" yaml:"multipathResilienceMode"`
}

