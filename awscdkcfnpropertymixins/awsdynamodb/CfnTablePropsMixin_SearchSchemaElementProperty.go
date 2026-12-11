package awsdynamodb


// An element in the search schema of a vector index.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   searchSchemaElementProperty := &SearchSchemaElementProperty{
//   	AttributeName: jsii.String("attributeName"),
//   	SearchSchemaElementType: jsii.String("searchSchemaElementType"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dynamodb-table-searchschemaelement.html
//
type CfnTablePropsMixin_SearchSchemaElementProperty struct {
	// The name of the attribute.
	//
	// This attribute must also be declared in the table's ``AttributeDefinitions``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dynamodb-table-searchschemaelement.html#cfn-dynamodb-table-searchschemaelement-attributename
	//
	AttributeName *string `field:"optional" json:"attributeName" yaml:"attributeName"`
	// The role of the attribute in the search schema.
	//
	// Valid values:
	//   +  ``HASH`` - A partition key that partitions the vector index for independent scaling. When specified, you must provide this attribute's value in the ``SearchConditionExpression``.
	//   +  ``INLINE_FILTER`` - An attribute projected into the vector index for filtering at the storage layer during search. Inline filters are optional in the ``SearchConditionExpression``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dynamodb-table-searchschemaelement.html#cfn-dynamodb-table-searchschemaelement-searchschemaelementtype
	//
	SearchSchemaElementType *string `field:"optional" json:"searchSchemaElementType" yaml:"searchSchemaElementType"`
}

