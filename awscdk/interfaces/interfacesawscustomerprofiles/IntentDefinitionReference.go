package interfacesawscustomerprofiles


// A reference to a IntentDefinition resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   intentDefinitionReference := &IntentDefinitionReference{
//   	DomainName: jsii.String("domainName"),
//   	IntentDefinitionArn: jsii.String("intentDefinitionArn"),
//   	IntentDomain: jsii.String("intentDomain"),
//   }
//
type IntentDefinitionReference struct {
	// The DomainName of the IntentDefinition resource.
	DomainName *string `field:"required" json:"domainName" yaml:"domainName"`
	// The ARN of the IntentDefinition resource.
	IntentDefinitionArn *string `field:"required" json:"intentDefinitionArn" yaml:"intentDefinitionArn"`
	// The IntentDomain of the IntentDefinition resource.
	IntentDomain *string `field:"required" json:"intentDomain" yaml:"intentDomain"`
}

