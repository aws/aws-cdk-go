package awsinspectorv2


// Properties for CfnCodeSecurityIntegrationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnCodeSecurityIntegrationMixinProps := &CfnCodeSecurityIntegrationMixinProps{
//   	CreateIntegrationDetails: &CreateDetailsProperty{
//   		GithubEnterprise: &CreateGitHubEnterpriseIntegrationDetailProperty{
//   			InstanceUrl: jsii.String("instanceUrl"),
//   			VpcConfiguration: &CodeSecurityIntegrationVpcConfigurationProperty{
//   				CodeConnectionsHostArn: jsii.String("codeConnectionsHostArn"),
//   				SecurityGroups: &[]*string{
//   					jsii.String("securityGroups"),
//   				},
//   				SubnetIds: &[]*string{
//   					jsii.String("subnetIds"),
//   				},
//   				TlsCertificate: jsii.String("tlsCertificate"),
//   				VpcEndpointId: jsii.String("vpcEndpointId"),
//   				VpcId: jsii.String("vpcId"),
//   			},
//   		},
//   		GitlabSelfManaged: &CreateGitLabSelfManagedIntegrationDetailProperty{
//   			AccessToken: jsii.String("accessToken"),
//   			InstanceUrl: jsii.String("instanceUrl"),
//   			VpcConfiguration: &CodeSecurityIntegrationVpcConfigurationProperty{
//   				CodeConnectionsHostArn: jsii.String("codeConnectionsHostArn"),
//   				SecurityGroups: &[]*string{
//   					jsii.String("securityGroups"),
//   				},
//   				SubnetIds: &[]*string{
//   					jsii.String("subnetIds"),
//   				},
//   				TlsCertificate: jsii.String("tlsCertificate"),
//   				VpcEndpointId: jsii.String("vpcEndpointId"),
//   				VpcId: jsii.String("vpcId"),
//   			},
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   	Type: jsii.String("type"),
//   	UpdateIntegrationDetails: &UpdateDetailsProperty{
//   		Github: &UpdateGitHubIntegrationDetailProperty{
//   			Code: jsii.String("code"),
//   			InstallationId: jsii.String("installationId"),
//   			StateToken: jsii.String("stateToken"),
//   		},
//   		GithubEnterpriseServer: &UpdateGitHubEnterpriseServerIntegrationDetailProperty{
//   			AppInstallation: &UpdateGitHubEnterpriseServerAppInstallationDetailProperty{
//   				Code: jsii.String("code"),
//   				InstallationId: jsii.String("installationId"),
//   				StateToken: jsii.String("stateToken"),
//   			},
//   			AppRegistration: &GitHubEnterpriseServerAppRegistrationDetailProperty{
//   				ManifestCode: jsii.String("manifestCode"),
//   			},
//   		},
//   		GitlabSelfManaged: &UpdateGitLabSelfManagedIntegrationDetailProperty{
//   			AuthCode: jsii.String("authCode"),
//   			StateToken: jsii.String("stateToken"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-inspectorv2-codesecurityintegration.html
//
type CfnCodeSecurityIntegrationMixinProps struct {
	// Contains details required to create a code security integration with a specific repository provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-inspectorv2-codesecurityintegration.html#cfn-inspectorv2-codesecurityintegration-createintegrationdetails
	//
	CreateIntegrationDetails interface{} `field:"optional" json:"createIntegrationDetails" yaml:"createIntegrationDetails"`
	// The name of the code security integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-inspectorv2-codesecurityintegration.html#cfn-inspectorv2-codesecurityintegration-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The tags to apply to the code security integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-inspectorv2-codesecurityintegration.html#cfn-inspectorv2-codesecurityintegration-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// The type of repository provider for the integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-inspectorv2-codesecurityintegration.html#cfn-inspectorv2-codesecurityintegration-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
	// The updated integration details specific to the repository provider type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-inspectorv2-codesecurityintegration.html#cfn-inspectorv2-codesecurityintegration-updateintegrationdetails
	//
	UpdateIntegrationDetails interface{} `field:"optional" json:"updateIntegrationDetails" yaml:"updateIntegrationDetails"`
}

