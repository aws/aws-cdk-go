package awss3outposts


// Contains the virtual private cloud (VPC) configuration for the specified access point.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3outposts as s3outposts } from '@aws-cdk/cfn-property-mixins';
//   const vpcConfigurationProperty: s3outposts.CfnAccessPointPropsMixin.VpcConfigurationProperty = {
//     vpcId: 'vpcId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3outposts-accesspoint-vpcconfiguration.html
//
type CfnAccessPointPropsMixin_VpcConfigurationProperty struct {
	// Virtual Private Cloud (VPC) Id from which AccessPoint will allow requests.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3outposts-accesspoint-vpcconfiguration.html#cfn-s3outposts-accesspoint-vpcconfiguration-vpcid
	//
	VpcId *string `field:"optional" json:"vpcId" yaml:"vpcId"`
}

