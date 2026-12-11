package awsapiportal


// Properties for CfnProductManagedApiAssociationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnProductManagedApiAssociationMixinProps := &CfnProductManagedApiAssociationMixinProps{
//   	ManagedApiIds: &[]*string{
//   		jsii.String("managedApiIds"),
//   	},
//   	ProductId: jsii.String("productId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productmanagedapiassociation.html
//
type CfnProductManagedApiAssociationMixinProps struct {
	// The identifiers of the Managed APIs to associate with the product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productmanagedapiassociation.html#cfn-apiportal-productmanagedapiassociation-managedapiids
	//
	ManagedApiIds *[]*string `field:"optional" json:"managedApiIds" yaml:"managedApiIds"`
	// The identifier of the product.
	//
	// The product must use CUSTOM API selection.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productmanagedapiassociation.html#cfn-apiportal-productmanagedapiassociation-productid
	//
	ProductId *string `field:"optional" json:"productId" yaml:"productId"`
}

