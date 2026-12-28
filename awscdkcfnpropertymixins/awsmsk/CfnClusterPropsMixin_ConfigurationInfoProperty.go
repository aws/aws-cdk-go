package awsmsk


// Specifies the configuration to use for the brokers.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const configurationInfoProperty: msk.CfnClusterPropsMixin.ConfigurationInfoProperty = {
//     arn: 'arn',
//     revision: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-configurationinfo.html
//
type CfnClusterPropsMixin_ConfigurationInfoProperty struct {
	// ARN of the configuration to use.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-configurationinfo.html#cfn-msk-cluster-configurationinfo-arn
	//
	Arn interface{} `field:"optional" json:"arn" yaml:"arn"`
	// The revision of the configuration to use.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-configurationinfo.html#cfn-msk-cluster-configurationinfo-revision
	//
	Revision *float64 `field:"optional" json:"revision" yaml:"revision"`
}

