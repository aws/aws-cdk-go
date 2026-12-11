package awsopensearchserverless


// Properties for defining a `CfnIndex`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var propertyMappingProperty_ PropertyMappingProperty
//
//   cfnIndexProps := &CfnIndexProps{
//   	CollectionEndpoint: jsii.String("collectionEndpoint"),
//   	IndexName: jsii.String("indexName"),
//
//   	// the properties below are optional
//   	Mappings: &MappingsProperty{
//   		Properties: map[string]interface{}{
//   			"propertiesKey": &PropertyMappingProperty{
//   				Type: jsii.String("type"),
//
//   				// the properties below are optional
//   				Analyzer: jsii.String("analyzer"),
//   				CompressionLevel: jsii.String("compressionLevel"),
//   				DataType: jsii.String("dataType"),
//   				Dimension: jsii.Number(123),
//   				Index: jsii.Boolean(false),
//   				Method: &MethodProperty{
//   					Name: jsii.String("name"),
//
//   					// the properties below are optional
//   					Engine: jsii.String("engine"),
//   					Parameters: &ParametersProperty{
//   						EfConstruction: jsii.Number(123),
//   						M: jsii.Number(123),
//   					},
//   					SpaceType: jsii.String("spaceType"),
//   				},
//   				Properties: map[string]interface{}{
//   					"propertiesKey": propertyMappingProperty_,
//   				},
//   				SpaceType: jsii.String("spaceType"),
//   				Value: jsii.String("value"),
//   			},
//   		},
//   	},
//   	Settings: &IndexSettingsProperty{
//   		Analysis: &AnalysisProperty{
//   			Analyzer: map[string]interface{}{
//   				"analyzerKey": &AnalyzerItemsProperty{
//   					CharFilter: &[]*string{
//   						jsii.String("charFilter"),
//   					},
//   					Filter: &[]*string{
//   						jsii.String("filter"),
//   					},
//   					Tokenizer: jsii.String("tokenizer"),
//   					Type: jsii.String("type"),
//   				},
//   			},
//   		},
//   		Index: &IndexProperty{
//   			Knn: jsii.Boolean(false),
//   			KnnAlgoParamEfSearch: jsii.Number(123),
//   			RefreshInterval: jsii.String("refreshInterval"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchserverless-index.html
//
type CfnIndexProps struct {
	// The endpoint for the collection.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchserverless-index.html#cfn-opensearchserverless-index-collectionendpoint
	//
	CollectionEndpoint *string `field:"required" json:"collectionEndpoint" yaml:"collectionEndpoint"`
	// The name of the OpenSearch Serverless index.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchserverless-index.html#cfn-opensearchserverless-index-indexname
	//
	IndexName *string `field:"required" json:"indexName" yaml:"indexName"`
	// Index mappings for the OpenSearch Serverless index.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchserverless-index.html#cfn-opensearchserverless-index-mappings
	//
	Mappings interface{} `field:"optional" json:"mappings" yaml:"mappings"`
	// Index settings for the OpenSearch Serverless index.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchserverless-index.html#cfn-opensearchserverless-index-settings
	//
	Settings interface{} `field:"optional" json:"settings" yaml:"settings"`
}

