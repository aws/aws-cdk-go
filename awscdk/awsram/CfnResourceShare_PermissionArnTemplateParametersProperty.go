package awsram


// Specifies a permission ARN and its template parameters for a resource share.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   permissionArnTemplateParametersProperty := &PermissionArnTemplateParametersProperty{
//   	PermissionArn: jsii.String("permissionArn"),
//
//   	// the properties below are optional
//   	PermissionTemplateParameters: &[]interface{}{
//   		&PermissionTemplateParameterProperty{
//   			Name: jsii.String("name"),
//   			Values: &[]*string{
//   				jsii.String("values"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-resourceshare-permissionarntemplateparameters.html
//
type CfnResourceShare_PermissionArnTemplateParametersProperty struct {
	// The Amazon Resource Name (ARN) of the permission.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-resourceshare-permissionarntemplateparameters.html#cfn-ram-resourceshare-permissionarntemplateparameters-permissionarn
	//
	PermissionArn *string `field:"required" json:"permissionArn" yaml:"permissionArn"`
	// The template parameters for the permission.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ram-resourceshare-permissionarntemplateparameters.html#cfn-ram-resourceshare-permissionarntemplateparameters-permissiontemplateparameters
	//
	PermissionTemplateParameters interface{} `field:"optional" json:"permissionTemplateParameters" yaml:"permissionTemplateParameters"`
}

