package awsinspectorv2


// Contains details required to update an integration with a self-managed GitLab instance.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   updateGitLabSelfManagedIntegrationDetailProperty := &UpdateGitLabSelfManagedIntegrationDetailProperty{
//   	AuthCode: jsii.String("authCode"),
//
//   	// the properties below are optional
//   	StateToken: jsii.String("stateToken"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updategitlabselfmanagedintegrationdetail.html
//
type CfnCodeSecurityIntegration_UpdateGitLabSelfManagedIntegrationDetailProperty struct {
	// The authorization code received from the self-managed GitLab instance to update the integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updategitlabselfmanagedintegrationdetail.html#cfn-inspectorv2-codesecurityintegration-updategitlabselfmanagedintegrationdetail-authcode
	//
	AuthCode *string `field:"required" json:"authCode" yaml:"authCode"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-updategitlabselfmanagedintegrationdetail.html#cfn-inspectorv2-codesecurityintegration-updategitlabselfmanagedintegrationdetail-statetoken
	//
	StateToken *string `field:"optional" json:"stateToken" yaml:"stateToken"`
}

