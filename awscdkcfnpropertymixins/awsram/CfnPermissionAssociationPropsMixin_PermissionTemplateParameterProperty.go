package awsram


// Specifies a template parameter name and its associated values for a managed permission.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   permissionTemplateParameterProperty := &PermissionTemplateParameterProperty{
//   	Name: jsii.String("name"),
//   	Values: &[]*string{
//   		jsii.String("values"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-permissionassociation-permissiontemplateparameter.html
//
type CfnPermissionAssociationPropsMixin_PermissionTemplateParameterProperty struct {
	// The name of the template parameter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-permissionassociation-permissiontemplateparameter.html#cfn-ram-permissionassociation-permissiontemplateparameter-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The values for the template parameter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-permissionassociation-permissiontemplateparameter.html#cfn-ram-permissionassociation-permissiontemplateparameter-values
	//
	Values *[]*string `field:"optional" json:"values" yaml:"values"`
}

