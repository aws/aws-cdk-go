package awsinspectorv2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   updateGitHubEnterpriseServerIntegrationDetailProperty := &UpdateGitHubEnterpriseServerIntegrationDetailProperty{
//   	AppInstallation: &UpdateGitHubEnterpriseServerAppInstallationDetailProperty{
//   		Code: jsii.String("code"),
//   		InstallationId: jsii.String("installationId"),
//   		StateToken: jsii.String("stateToken"),
//   	},
//   	AppRegistration: &GitHubEnterpriseServerAppRegistrationDetailProperty{
//   		ManifestCode: jsii.String("manifestCode"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updategithubenterpriseserverintegrationdetail.html
//
type CfnCodeSecurityIntegrationPropsMixin_UpdateGitHubEnterpriseServerIntegrationDetailProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updategithubenterpriseserverintegrationdetail.html#cfn-inspectorv2-codesecurityintegration-updategithubenterpriseserverintegrationdetail-appinstallation
	//
	AppInstallation interface{} `field:"optional" json:"appInstallation" yaml:"appInstallation"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updategithubenterpriseserverintegrationdetail.html#cfn-inspectorv2-codesecurityintegration-updategithubenterpriseserverintegrationdetail-appregistration
	//
	AppRegistration interface{} `field:"optional" json:"appRegistration" yaml:"appRegistration"`
}

