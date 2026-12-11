package awselasticloadbalancingproxy


// A subnet the proxy is deployed into, together with the Availability Zone that contains it.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   subnetAndZoneProperty := &SubnetAndZoneProperty{
//   	SubnetId: jsii.String("subnetId"),
//   	ZoneId: jsii.String("zoneId"),
//   	ZoneName: jsii.String("zoneName"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-subnetandzone.html
//
type CfnProxyPropsMixin_SubnetAndZoneProperty struct {
	// The ID of the subnet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-subnetandzone.html#cfn-elasticloadbalancingproxy-proxy-subnetandzone-subnetid
	//
	SubnetId *string `field:"optional" json:"subnetId" yaml:"subnetId"`
	// The ID of the Availability Zone that contains the subnet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-subnetandzone.html#cfn-elasticloadbalancingproxy-proxy-subnetandzone-zoneid
	//
	ZoneId *string `field:"optional" json:"zoneId" yaml:"zoneId"`
	// The name of the Availability Zone that contains the subnet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-subnetandzone.html#cfn-elasticloadbalancingproxy-proxy-subnetandzone-zonename
	//
	ZoneName *string `field:"optional" json:"zoneName" yaml:"zoneName"`
}

