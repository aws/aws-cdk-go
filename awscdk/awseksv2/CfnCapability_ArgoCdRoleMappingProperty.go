package awseksv2


// A mapping between an Argo CD role and IAM Identity CenterIAM;
//
// Identity Center identities. This defines which users or groups have specific permissions in Argo CD.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   argoCdRoleMappingProperty := &ArgoCdRoleMappingProperty{
//   	Identities: &[]interface{}{
//   		&SsoIdentityProperty{
//   			Id: jsii.String("id"),
//   			Type: jsii.String("type"),
//   		},
//   	},
//   	Role: jsii.String("role"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eks-capability-argocdrolemapping.html
//
type CfnCapability_ArgoCdRoleMappingProperty struct {
	// A list of IAM Identity CenterIAM;
	//
	// Identity Center identities (users or groups) that should be assigned this Argo CD role.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eks-capability-argocdrolemapping.html#cfn-eks-capability-argocdrolemapping-identities
	//
	Identities interface{} `field:"required" json:"identities" yaml:"identities"`
	// The Argo CD role to assign. Valid values are:.
	//
	// - `ADMIN` – Full administrative access to Argo CD.
	// - `EDITOR` – Edit access to Argo CD resources.
	// - `VIEWER` – Read-only access to Argo CD resources.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eks-capability-argocdrolemapping.html#cfn-eks-capability-argocdrolemapping-role
	//
	Role *string `field:"required" json:"role" yaml:"role"`
}

