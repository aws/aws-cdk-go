package awsquicksight


// Dataset schema.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dataSetSchemaProperty: quicksight.CfnTemplatePropsMixin.DataSetSchemaProperty = {
//     columnSchemaList: [{
//       dataType: 'dataType',
//       geographicRole: 'geographicRole',
//       name: 'name',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-datasetschema.html
//
type CfnTemplatePropsMixin_DataSetSchemaProperty struct {
	// A structure containing the list of column schemas.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-datasetschema.html#cfn-quicksight-template-datasetschema-columnschemalist
	//
	ColumnSchemaList interface{} `field:"optional" json:"columnSchemaList" yaml:"columnSchemaList"`
}

