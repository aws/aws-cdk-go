package awsinspectorv2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   updateGitHubEnterpriseServerAppInstallationDetailProperty := &UpdateGitHubEnterpriseServerAppInstallationDetailProperty{
//   	Code: jsii.String("code"),
//   	InstallationId: jsii.String("installationId"),
//   	StateToken: jsii.String("stateToken"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updategithubenterpriseserverappinstallationdetail.html
//
type CfnCodeSecurityIntegrationPropsMixin_UpdateGitHubEnterpriseServerAppInstallationDetailProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updategithubenterpriseserverappinstallationdetail.html#cfn-inspectorv2-codesecurityintegration-updategithubenterpriseserverappinstallationdetail-code
	//
	Code *string `field:"optional" json:"code" yaml:"code"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updategithubenterpriseserverappinstallationdetail.html#cfn-inspectorv2-codesecurityintegration-updategithubenterpriseserverappinstallationdetail-installationid
	//
	InstallationId *string `field:"optional" json:"installationId" yaml:"installationId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updategithubenterpriseserverappinstallationdetail.html#cfn-inspectorv2-codesecurityintegration-updategithubenterpriseserverappinstallationdetail-statetoken
	//
	StateToken *string `field:"optional" json:"stateToken" yaml:"stateToken"`
}

