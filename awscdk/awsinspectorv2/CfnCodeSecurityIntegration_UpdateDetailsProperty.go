package awsinspectorv2


// Contains details required to update a code security integration with a specific repository provider.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   updateDetailsProperty := &UpdateDetailsProperty{
//   	Github: &UpdateGitHubIntegrationDetailProperty{
//   		Code: jsii.String("code"),
//   		InstallationId: jsii.String("installationId"),
//
//   		// the properties below are optional
//   		StateToken: jsii.String("stateToken"),
//   	},
//   	GithubEnterpriseServer: &UpdateGitHubEnterpriseServerIntegrationDetailProperty{
//   		AppInstallation: &UpdateGitHubEnterpriseServerAppInstallationDetailProperty{
//   			Code: jsii.String("code"),
//   			InstallationId: jsii.String("installationId"),
//
//   			// the properties below are optional
//   			StateToken: jsii.String("stateToken"),
//   		},
//   		AppRegistration: &GitHubEnterpriseServerAppRegistrationDetailProperty{
//   			ManifestCode: jsii.String("manifestCode"),
//   		},
//   	},
//   	GitlabSelfManaged: &UpdateGitLabSelfManagedIntegrationDetailProperty{
//   		AuthCode: jsii.String("authCode"),
//
//   		// the properties below are optional
//   		StateToken: jsii.String("stateToken"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updatedetails.html
//
type CfnCodeSecurityIntegration_UpdateDetailsProperty struct {
	// Details specific to updating an integration with GitHub.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updatedetails.html#cfn-inspectorv2-codesecurityintegration-updatedetails-github
	//
	Github interface{} `field:"optional" json:"github" yaml:"github"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updatedetails.html#cfn-inspectorv2-codesecurityintegration-updatedetails-githubenterpriseserver
	//
	GithubEnterpriseServer interface{} `field:"optional" json:"githubEnterpriseServer" yaml:"githubEnterpriseServer"`
	// Details specific to updating an integration with a self-managed GitLab instance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updatedetails.html#cfn-inspectorv2-codesecurityintegration-updatedetails-gitlabselfmanaged
	//
	GitlabSelfManaged interface{} `field:"optional" json:"gitlabSelfManaged" yaml:"gitlabSelfManaged"`
}

