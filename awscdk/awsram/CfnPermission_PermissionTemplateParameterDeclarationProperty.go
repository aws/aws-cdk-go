package awsram


// A template parameter declared by a customer managed permission's policy template.
//
// The name is used as the placeholder in the policy template using the syntax @{parameterName}.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   permissionTemplateParameterDeclarationProperty := &PermissionTemplateParameterDeclarationProperty{
//   	Description: jsii.String("description"),
//   	Name: jsii.String("name"),
//   	Type: jsii.String("type"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-permission-permissiontemplateparameterdeclaration.html
//
type CfnPermission_PermissionTemplateParameterDeclarationProperty struct {
	// A description of the template parameter that helps consumers understand what value to provide.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-permission-permissiontemplateparameterdeclaration.html#cfn-ram-permission-permissiontemplateparameterdeclaration-description
	//
	Description *string `field:"required" json:"description" yaml:"description"`
	// The name of the template parameter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-permission-permissiontemplateparameterdeclaration.html#cfn-ram-permission-permissiontemplateparameterdeclaration-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// The type of the template parameter.
	//
	// STRING substitutes a single string value directly into the template; STRING_LIST expands one or more string values to an array in the rendered policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-permission-permissiontemplateparameterdeclaration.html#cfn-ram-permission-permissiontemplateparameterdeclaration-type
	//
	Type *string `field:"required" json:"type" yaml:"type"`
}

