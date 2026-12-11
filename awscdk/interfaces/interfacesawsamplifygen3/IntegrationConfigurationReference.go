package interfacesawsamplifygen3


// A reference to a IntegrationConfiguration resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   integrationConfigurationReference := &IntegrationConfigurationReference{
//   	IntegrationArn: jsii.String("integrationArn"),
//   	IntegrationName: jsii.String("integrationName"),
//   }
//
type IntegrationConfigurationReference struct {
	// The IntegrationArn of the IntegrationConfiguration resource.
	IntegrationArn *string `field:"required" json:"integrationArn" yaml:"integrationArn"`
	// The IntegrationName of the IntegrationConfiguration resource.
	IntegrationName *string `field:"required" json:"integrationName" yaml:"integrationName"`
}

