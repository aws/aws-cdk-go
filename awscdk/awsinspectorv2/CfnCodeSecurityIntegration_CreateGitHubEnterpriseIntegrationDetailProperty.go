package awsinspectorv2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   createGitHubEnterpriseIntegrationDetailProperty := &CreateGitHubEnterpriseIntegrationDetailProperty{
//   	InstanceUrl: jsii.String("instanceUrl"),
//
//   	// the properties below are optional
//   	VpcConfiguration: &CodeSecurityIntegrationVpcConfigurationProperty{
//   		VpcEndpointId: jsii.String("vpcEndpointId"),
//   		VpcId: jsii.String("vpcId"),
//
//   		// the properties below are optional
//   		CodeConnectionsHostArn: jsii.String("codeConnectionsHostArn"),
//   		SecurityGroups: &[]*string{
//   			jsii.String("securityGroups"),
//   		},
//   		SubnetIds: &[]*string{
//   			jsii.String("subnetIds"),
//   		},
//   		TlsCertificate: jsii.String("tlsCertificate"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-creategithubenterpriseintegrationdetail.html
//
type CfnCodeSecurityIntegration_CreateGitHubEnterpriseIntegrationDetailProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-creategithubenterpriseintegrationdetail.html#cfn-inspectorv2-codesecurityintegration-creategithubenterpriseintegrationdetail-instanceurl
	//
	InstanceUrl *string `field:"required" json:"instanceUrl" yaml:"instanceUrl"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-creategithubenterpriseintegrationdetail.html#cfn-inspectorv2-codesecurityintegration-creategithubenterpriseintegrationdetail-vpcconfiguration
	//
	VpcConfiguration interface{} `field:"optional" json:"vpcConfiguration" yaml:"vpcConfiguration"`
}

