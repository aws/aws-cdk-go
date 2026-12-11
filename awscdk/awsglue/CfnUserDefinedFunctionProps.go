package awsglue


// Properties for defining a `CfnUserDefinedFunction`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnUserDefinedFunctionProps := &CfnUserDefinedFunctionProps{
//   	DatabaseName: jsii.String("databaseName"),
//   	FunctionName: jsii.String("functionName"),
//
//   	// the properties below are optional
//   	ArtifactLocation: jsii.String("artifactLocation"),
//   	ClassName: jsii.String("className"),
//   	FunctionType: jsii.String("functionType"),
//   	GovernanceMode: jsii.String("governanceMode"),
//   	OwnerName: jsii.String("ownerName"),
//   	OwnerType: jsii.String("ownerType"),
//   	ResourceUris: &[]interface{}{
//   		&ResourceUriProperty{
//   			LastModified: jsii.String("lastModified"),
//   			ResourceType: jsii.String("resourceType"),
//   			Uri: jsii.String("uri"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-glue-userdefinedfunction.html
//
type CfnUserDefinedFunctionProps struct {
	// The name of the catalog database in which the function is located.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-glue-userdefinedfunction.html#cfn-glue-userdefinedfunction-databasename
	//
	DatabaseName *string `field:"required" json:"databaseName" yaml:"databaseName"`
	// The name of the function.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-glue-userdefinedfunction.html#cfn-glue-userdefinedfunction-functionname
	//
	FunctionName *string `field:"required" json:"functionName" yaml:"functionName"`
	// The registered Amazon S3 location that contains the function artifacts.
	//
	// Required when GovernanceMode is LAKE_FORMATION.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-glue-userdefinedfunction.html#cfn-glue-userdefinedfunction-artifactlocation
	//
	ArtifactLocation *string `field:"optional" json:"artifactLocation" yaml:"artifactLocation"`
	// The Java class that contains the function code.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-glue-userdefinedfunction.html#cfn-glue-userdefinedfunction-classname
	//
	ClassName *string `field:"optional" json:"className" yaml:"className"`
	// The type of the function.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-glue-userdefinedfunction.html#cfn-glue-userdefinedfunction-functiontype
	//
	FunctionType *string `field:"optional" json:"functionType" yaml:"functionType"`
	// How access to the function is governed.
	//
	// The mode cannot be changed after creation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-glue-userdefinedfunction.html#cfn-glue-userdefinedfunction-governancemode
	//
	GovernanceMode *string `field:"optional" json:"governanceMode" yaml:"governanceMode"`
	// The owner of the function.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-glue-userdefinedfunction.html#cfn-glue-userdefinedfunction-ownername
	//
	OwnerName *string `field:"optional" json:"ownerName" yaml:"ownerName"`
	// The owner type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-glue-userdefinedfunction.html#cfn-glue-userdefinedfunction-ownertype
	//
	OwnerType *string `field:"optional" json:"ownerType" yaml:"ownerType"`
	// The resource URIs for the function.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-glue-userdefinedfunction.html#cfn-glue-userdefinedfunction-resourceuris
	//
	ResourceUris interface{} `field:"optional" json:"resourceUris" yaml:"resourceUris"`
}

