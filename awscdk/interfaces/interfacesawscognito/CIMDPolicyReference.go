package interfacesawscognito


// A reference to a CIMDPolicy resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cIMDPolicyReference := &CIMDPolicyReference{
//   	CimdPolicyId: jsii.String("cimdPolicyId"),
//   	UserPoolId: jsii.String("userPoolId"),
//   }
//
type CIMDPolicyReference struct {
	// The CIMDPolicyId of the CIMDPolicy resource.
	CimdPolicyId *string `field:"required" json:"cimdPolicyId" yaml:"cimdPolicyId"`
	// The UserPoolId of the CIMDPolicy resource.
	UserPoolId *string `field:"required" json:"userPoolId" yaml:"userPoolId"`
}

