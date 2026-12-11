package awsdynamodb


// Contains the configuration settings for a vector index, including the index name, vector attribute, dimensions, distance function, search schema, and projection.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   vectorIndexProperty := &VectorIndexProperty{
//   	Dimensions: jsii.Number(123),
//   	DistanceFunction: jsii.String("distanceFunction"),
//   	IndexName: jsii.String("indexName"),
//   	Projection: &ProjectionProperty{
//   		NonKeyAttributes: &[]*string{
//   			jsii.String("nonKeyAttributes"),
//   		},
//   		ProjectionType: jsii.String("projectionType"),
//   	},
//   	VectorAttribute: &VectorAttributeProperty{
//   		AttributeName: jsii.String("attributeName"),
//   	},
//
//   	// the properties below are optional
//   	SearchSchema: &[]interface{}{
//   		&SearchSchemaElementProperty{
//   			AttributeName: jsii.String("attributeName"),
//   			SearchSchemaElementType: jsii.String("searchSchemaElementType"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dynamodb-table-vectorindex.html
//
type CfnTable_VectorIndexProperty struct {
	// The number of dimensions in each vector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dynamodb-table-vectorindex.html#cfn-dynamodb-table-vectorindex-dimensions
	//
	Dimensions *float64 `field:"required" json:"dimensions" yaml:"dimensions"`
	// The distance function used to calculate similarity between vectors.
	//
	// Valid values: ``COSINE``, ``EUCLIDEAN``, ``DOT_PRODUCT``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dynamodb-table-vectorindex.html#cfn-dynamodb-table-vectorindex-distancefunction
	//
	DistanceFunction *string `field:"required" json:"distanceFunction" yaml:"distanceFunction"`
	// The name of the vector index.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dynamodb-table-vectorindex.html#cfn-dynamodb-table-vectorindex-indexname
	//
	IndexName *string `field:"required" json:"indexName" yaml:"indexName"`
	// Represents attributes that are copied (projected) from the table into an index.
	//
	// These are in addition to the primary key attributes and index key attributes, which are automatically projected.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dynamodb-table-vectorindex.html#cfn-dynamodb-table-vectorindex-projection
	//
	Projection interface{} `field:"required" json:"projection" yaml:"projection"`
	// The definition of a vector attribute for a vector index.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dynamodb-table-vectorindex.html#cfn-dynamodb-table-vectorindex-vectorattribute
	//
	VectorAttribute interface{} `field:"required" json:"vectorAttribute" yaml:"vectorAttribute"`
	// The search schema that defines partition key and inline filter attributes for the vector index.
	//
	// Every attribute that you reference in ``SearchSchema`` must also be declared in the table's ``AttributeDefinitions``, the same way key attributes are declared for a global secondary index. Otherwise, the request fails with a ``ValidationException``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dynamodb-table-vectorindex.html#cfn-dynamodb-table-vectorindex-searchschema
	//
	SearchSchema interface{} `field:"optional" json:"searchSchema" yaml:"searchSchema"`
}

