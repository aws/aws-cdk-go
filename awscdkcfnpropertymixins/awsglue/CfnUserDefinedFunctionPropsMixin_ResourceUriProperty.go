package awsglue


// The URIs for function resources.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   resourceUriProperty := &ResourceUriProperty{
//   	LastModified: jsii.String("lastModified"),
//   	ResourceType: jsii.String("resourceType"),
//   	Uri: jsii.String("uri"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-userdefinedfunction-resourceuri.html
//
type CfnUserDefinedFunctionPropsMixin_ResourceUriProperty struct {
	// The time at which Glue recorded the resource as last modified in Amazon S3 for a Lake Formation governed function.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-userdefinedfunction-resourceuri.html#cfn-glue-userdefinedfunction-resourceuri-lastmodified
	//
	LastModified *string `field:"optional" json:"lastModified" yaml:"lastModified"`
	// The type of the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-userdefinedfunction-resourceuri.html#cfn-glue-userdefinedfunction-resourceuri-resourcetype
	//
	ResourceType *string `field:"optional" json:"resourceType" yaml:"resourceType"`
	// The URI for accessing the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-glue-userdefinedfunction-resourceuri.html#cfn-glue-userdefinedfunction-resourceuri-uri
	//
	Uri *string `field:"optional" json:"uri" yaml:"uri"`
}

