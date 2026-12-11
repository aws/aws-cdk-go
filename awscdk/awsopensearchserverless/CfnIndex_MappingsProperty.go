package awsopensearchserverless


// Index mappings for the OpenSearch Serverless index.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var propertyMappingProperty_ PropertyMappingProperty
//
//   mappingsProperty := &MappingsProperty{
//   	Properties: map[string]interface{}{
//   		"propertiesKey": &PropertyMappingProperty{
//   			Type: jsii.String("type"),
//
//   			// the properties below are optional
//   			Analyzer: jsii.String("analyzer"),
//   			CompressionLevel: jsii.String("compressionLevel"),
//   			DataType: jsii.String("dataType"),
//   			Dimension: jsii.Number(123),
//   			Index: jsii.Boolean(false),
//   			Method: &MethodProperty{
//   				Name: jsii.String("name"),
//
//   				// the properties below are optional
//   				Engine: jsii.String("engine"),
//   				Parameters: &ParametersProperty{
//   					EfConstruction: jsii.Number(123),
//   					M: jsii.Number(123),
//   				},
//   				SpaceType: jsii.String("spaceType"),
//   			},
//   			Properties: map[string]interface{}{
//   				"propertiesKey": propertyMappingProperty_,
//   			},
//   			SpaceType: jsii.String("spaceType"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchserverless-index-mappings.html
//
type CfnIndex_MappingsProperty struct {
	// Nested fields within an object or nested field type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchserverless-index-mappings.html#cfn-opensearchserverless-index-mappings-properties
	//
	Properties interface{} `field:"optional" json:"properties" yaml:"properties"`
}

