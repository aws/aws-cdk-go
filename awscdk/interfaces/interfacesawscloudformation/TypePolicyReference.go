package interfacesawscloudformation


// A reference to a TypePolicy resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   typePolicyReference := &TypePolicyReference{
//   	TypeArn: jsii.String("typeArn"),
//   }
//
type TypePolicyReference struct {
	// The TypeArn of the TypePolicy resource.
	TypeArn *string `field:"required" json:"typeArn" yaml:"typeArn"`
}

