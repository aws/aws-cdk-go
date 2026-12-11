package interfacesawsredshiftserverless


// A reference to a ExpressConfiguration resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   expressConfigurationReference := &ExpressConfigurationReference{
//   	WorkgroupName: jsii.String("workgroupName"),
//   }
//
type ExpressConfigurationReference struct {
	// The WorkgroupName of the ExpressConfiguration resource.
	WorkgroupName *string `field:"required" json:"workgroupName" yaml:"workgroupName"`
}

