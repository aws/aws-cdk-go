package awssagemaker


// The dataset format of the data to monitor.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const datasetFormatProperty: sagemaker.CfnModelBiasJobDefinitionPropsMixin.DatasetFormatProperty = {
//     csv: {
//       header: false,
//     },
//     json: {
//       line: false,
//     },
//     parquet: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelbiasjobdefinition-datasetformat.html
//
type CfnModelBiasJobDefinitionPropsMixin_DatasetFormatProperty struct {
	// The CSV format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelbiasjobdefinition-datasetformat.html#cfn-sagemaker-modelbiasjobdefinition-datasetformat-csv
	//
	Csv interface{} `field:"optional" json:"csv" yaml:"csv"`
	// The Json format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelbiasjobdefinition-datasetformat.html#cfn-sagemaker-modelbiasjobdefinition-datasetformat-json
	//
	Json interface{} `field:"optional" json:"json" yaml:"json"`
	// A flag indicate if the dataset format is Parquet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelbiasjobdefinition-datasetformat.html#cfn-sagemaker-modelbiasjobdefinition-datasetformat-parquet
	//
	Parquet interface{} `field:"optional" json:"parquet" yaml:"parquet"`
}

