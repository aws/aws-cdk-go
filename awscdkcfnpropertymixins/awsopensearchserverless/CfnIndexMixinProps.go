package awsopensearchserverless


// Properties for CfnIndexPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var propertyMappingProperty_ PropertyMappingProperty
//
//   cfnIndexMixinProps := &CfnIndexMixinProps{
//   	CollectionEndpoint: jsii.String("collectionEndpoint"),
//   	IndexName: jsii.String("indexName"),
//   	Mappings: &MappingsProperty{
//   		Properties: map[string]interface{}{
//   			"propertiesKey": &PropertyMappingProperty{
//   				Analyzer: jsii.String("analyzer"),
//   				CompressionLevel: jsii.String("compressionLevel"),
//   				DataType: jsii.String("dataType"),
//   				Dimension: jsii.Number(123),
//   				Index: jsii.Boolean(false),
//   				Method: &MethodProperty{
//   					Engine: jsii.String("engine"),
//   					Name: jsii.String("name"),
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
//   				Type: jsii.String("type"),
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
type CfnIndexMixinProps struct {
	// The endpoint for the collection.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchserverless-index.html#cfn-opensearchserverless-index-collectionendpoint
	//
	CollectionEndpoint *string `field:"optional" json:"collectionEndpoint" yaml:"collectionEndpoint"`
	// The name of the OpenSearch Serverless index.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchserverless-index.html#cfn-opensearchserverless-index-indexname
	//
	IndexName *string `field:"optional" json:"indexName" yaml:"indexName"`
	// Index mappings for the OpenSearch Serverless index.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchserverless-index.html#cfn-opensearchserverless-index-mappings
	//
	Mappings interface{} `field:"optional" json:"mappings" yaml:"mappings"`
	// Index settings for the OpenSearch Serverless index.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchserverless-index.html#cfn-opensearchserverless-index-settings
	//
	Settings interface{} `field:"optional" json:"settings" yaml:"settings"`
}

