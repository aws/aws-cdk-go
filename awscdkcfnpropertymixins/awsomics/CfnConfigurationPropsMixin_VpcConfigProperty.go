package awsomics


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   vpcConfigProperty := &VpcConfigProperty{
//   	SecurityGroupIds: &[]*string{
//   		jsii.String("securityGroupIds"),
//   	},
//   	SubnetIds: &[]*string{
//   		jsii.String("subnetIds"),
//   	},
//   	VpcOwnerAccountId: jsii.String("vpcOwnerAccountId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-omics-configuration-vpcconfig.html
//
type CfnConfigurationPropsMixin_VpcConfigProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-omics-configuration-vpcconfig.html#cfn-omics-configuration-vpcconfig-securitygroupids
	//
	SecurityGroupIds *[]*string `field:"optional" json:"securityGroupIds" yaml:"securityGroupIds"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-omics-configuration-vpcconfig.html#cfn-omics-configuration-vpcconfig-subnetids
	//
	SubnetIds *[]*string `field:"optional" json:"subnetIds" yaml:"subnetIds"`
	// The Amazon Web Services account ID of the cross-account VPC owner for RAM-shared VPC configurations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-omics-configuration-vpcconfig.html#cfn-omics-configuration-vpcconfig-vpcowneraccountid
	//
	VpcOwnerAccountId *string `field:"optional" json:"vpcOwnerAccountId" yaml:"vpcOwnerAccountId"`
}

