package awsinspectorv2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   gitHubEnterpriseServerAppRegistrationDetailProperty := &GitHubEnterpriseServerAppRegistrationDetailProperty{
//   	ManifestCode: jsii.String("manifestCode"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-githubenterpriseserverappregistrationdetail.html
//
type CfnCodeSecurityIntegrationPropsMixin_GitHubEnterpriseServerAppRegistrationDetailProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-codesecurityintegration-githubenterpriseserverappregistrationdetail.html#cfn-inspectorv2-codesecurityintegration-githubenterpriseserverappregistrationdetail-manifestcode
	//
	ManifestCode *string `field:"optional" json:"manifestCode" yaml:"manifestCode"`
}

