package awstransfer


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_transfer as transfer } from '@aws-cdk/cfn-property-mixins';
//   const endpointDetailsProperty: transfer.CfnWebAppPropsMixin.EndpointDetailsProperty = {
//     vpc: {
//       ipAddressType: 'ipAddressType',
//       securityGroupIds: ['securityGroupIds'],
//       subnetIds: ['subnetIds'],
//       vpcId: 'vpcId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-webapp-endpointdetails.html
//
type CfnWebAppPropsMixin_EndpointDetailsProperty struct {
	// You can provide a structure that contains the details for the VPC endpoint to use with your web app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-webapp-endpointdetails.html#cfn-transfer-webapp-endpointdetails-vpc
	//
	Vpc interface{} `field:"optional" json:"vpc" yaml:"vpc"`
}

