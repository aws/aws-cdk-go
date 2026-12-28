package awsredshiftserverless


// The VPC endpoint object.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshiftserverless as redshiftserverless } from '@aws-cdk/cfn-property-mixins';
//   const endpointProperty: redshiftserverless.CfnWorkgroupPropsMixin.EndpointProperty = {
//     address: 'address',
//     port: 123,
//     vpcEndpoints: [{
//       networkInterfaces: [{
//         availabilityZone: 'availabilityZone',
//         networkInterfaceId: 'networkInterfaceId',
//         privateIpAddress: 'privateIpAddress',
//         subnetId: 'subnetId',
//       }],
//       vpcEndpointId: 'vpcEndpointId',
//       vpcId: 'vpcId',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-workgroup-endpoint.html
//
type CfnWorkgroupPropsMixin_EndpointProperty struct {
	// The DNS address of the VPC endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-workgroup-endpoint.html#cfn-redshiftserverless-workgroup-endpoint-address
	//
	Address *string `field:"optional" json:"address" yaml:"address"`
	// The port that Amazon Redshift Serverless listens on.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-workgroup-endpoint.html#cfn-redshiftserverless-workgroup-endpoint-port
	//
	Port *float64 `field:"optional" json:"port" yaml:"port"`
	// An array of `VpcEndpoint` objects.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-workgroup-endpoint.html#cfn-redshiftserverless-workgroup-endpoint-vpcendpoints
	//
	VpcEndpoints interface{} `field:"optional" json:"vpcEndpoints" yaml:"vpcEndpoints"`
}

