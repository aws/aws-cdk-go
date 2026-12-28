package awsinspectorv2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   codeSecurityIntegrationVpcConfigurationProperty := &CodeSecurityIntegrationVpcConfigurationProperty{
//   	VpcEndpointId: jsii.String("vpcEndpointId"),
//   	VpcId: jsii.String("vpcId"),
//
//   	// the properties below are optional
//   	CodeConnectionsHostArn: jsii.String("codeConnectionsHostArn"),
//   	SecurityGroups: &[]*string{
//   		jsii.String("securityGroups"),
//   	},
//   	SubnetIds: &[]*string{
//   		jsii.String("subnetIds"),
//   	},
//   	TlsCertificate: jsii.String("tlsCertificate"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration.html
//
type CfnCodeSecurityIntegration_CodeSecurityIntegrationVpcConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration.html#cfn-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration-vpcendpointid
	//
	VpcEndpointId *string `field:"required" json:"vpcEndpointId" yaml:"vpcEndpointId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration.html#cfn-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration-vpcid
	//
	VpcId *string `field:"required" json:"vpcId" yaml:"vpcId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration.html#cfn-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration-codeconnectionshostarn
	//
	CodeConnectionsHostArn *string `field:"optional" json:"codeConnectionsHostArn" yaml:"codeConnectionsHostArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration.html#cfn-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration-securitygroups
	//
	SecurityGroups *[]*string `field:"optional" json:"securityGroups" yaml:"securityGroups"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration.html#cfn-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration-subnetids
	//
	SubnetIds *[]*string `field:"optional" json:"subnetIds" yaml:"subnetIds"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration.html#cfn-inspectorv2-codesecurityintegration-codesecurityintegrationvpcconfiguration-tlscertificate
	//
	TlsCertificate *string `field:"optional" json:"tlsCertificate" yaml:"tlsCertificate"`
}

