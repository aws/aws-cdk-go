package awsram


// A template parameter declared by a customer managed permission's policy template.
//
// The name is used as the placeholder in the policy template using the syntax @{parameterName}.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ram as ram } from '@aws-cdk/cfn-property-mixins';
//   const permissionTemplateParameterDeclarationProperty: ram.CfnPermissionPropsMixin.PermissionTemplateParameterDeclarationProperty = {
//     description: 'description',
//     name: 'name',
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-permission-permissiontemplateparameterdeclaration.html
//
type CfnPermissionPropsMixin_PermissionTemplateParameterDeclarationProperty struct {
	// A description of the template parameter that helps consumers understand what value to provide.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-permission-permissiontemplateparameterdeclaration.html#cfn-ram-permission-permissiontemplateparameterdeclaration-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The name of the template parameter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-permission-permissiontemplateparameterdeclaration.html#cfn-ram-permission-permissiontemplateparameterdeclaration-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The type of the template parameter.
	//
	// STRING substitutes a single string value directly into the template; STRING_LIST expands one or more string values to an array in the rendered policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-permission-permissiontemplateparameterdeclaration.html#cfn-ram-permission-permissiontemplateparameterdeclaration-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

