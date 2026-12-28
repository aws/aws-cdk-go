package awsappintegrations


// The contact handling configuration for the application.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   contactHandlingProperty := &ContactHandlingProperty{
//   	Scope: jsii.String("scope"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-appintegrations-application-contacthandling.html
//
type CfnApplicationPropsMixin_ContactHandlingProperty struct {
	// Indicates whether the application refreshes for each contact or refreshes only with each new browser session.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-appintegrations-application-contacthandling.html#cfn-appintegrations-application-contacthandling-scope
	//
	Scope *string `field:"optional" json:"scope" yaml:"scope"`
}

