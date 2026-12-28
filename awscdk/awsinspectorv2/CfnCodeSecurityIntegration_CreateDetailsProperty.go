package awsinspectorv2


// Contains details required to create a code security integration with a specific repository provider.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   createDetailsProperty := &CreateDetailsProperty{
//   	GithubEnterprise: &CreateGitHubEnterpriseIntegrationDetailProperty{
//   		InstanceUrl: jsii.String("instanceUrl"),
//
//   		// the properties below are optional
//   		VpcConfiguration: &CodeSecurityIntegrationVpcConfigurationProperty{
//   			VpcEndpointId: jsii.String("vpcEndpointId"),
//   			VpcId: jsii.String("vpcId"),
//
//   			// the properties below are optional
//   			CodeConnectionsHostArn: jsii.String("codeConnectionsHostArn"),
//   			SecurityGroups: &[]*string{
//   				jsii.String("securityGroups"),
//   			},
//   			SubnetIds: &[]*string{
//   				jsii.String("subnetIds"),
//   			},
//   			TlsCertificate: jsii.String("tlsCertificate"),
//   		},
//   	},
//   	GitlabSelfManaged: &CreateGitLabSelfManagedIntegrationDetailProperty{
//   		AccessToken: jsii.String("accessToken"),
//   		InstanceUrl: jsii.String("instanceUrl"),
//
//   		// the properties below are optional
//   		VpcConfiguration: &CodeSecurityIntegrationVpcConfigurationProperty{
//   			VpcEndpointId: jsii.String("vpcEndpointId"),
//   			VpcId: jsii.String("vpcId"),
//
//   			// the properties below are optional
//   			CodeConnectionsHostArn: jsii.String("codeConnectionsHostArn"),
//   			SecurityGroups: &[]*string{
//   				jsii.String("securityGroups"),
//   			},
//   			SubnetIds: &[]*string{
//   				jsii.String("subnetIds"),
//   			},
//   			TlsCertificate: jsii.String("tlsCertificate"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-createdetails.html
//
type CfnCodeSecurityIntegration_CreateDetailsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-createdetails.html#cfn-inspectorv2-codesecurityintegration-createdetails-githubenterprise
	//
	GithubEnterprise interface{} `field:"optional" json:"githubEnterprise" yaml:"githubEnterprise"`
	// Details specific to creating an integration with a self-managed GitLab instance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-createdetails.html#cfn-inspectorv2-codesecurityintegration-createdetails-gitlabselfmanaged
	//
	GitlabSelfManaged interface{} `field:"optional" json:"gitlabSelfManaged" yaml:"gitlabSelfManaged"`
}

