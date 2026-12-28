package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const topicConfigurationProperty: quicksight.CfnTemplatePropsMixin.TopicConfigurationProperty = {
//     columnGroupSchemaList: [{
//       columnGroupColumnSchemaList: [{
//         name: 'name',
//       }],
//       name: 'name',
//     }],
//     dataSetSchema: {
//       columnSchemaList: [{
//         dataType: 'dataType',
//         geographicRole: 'geographicRole',
//         name: 'name',
//       }],
//     },
//     placeholder: 'placeholder',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-topicconfiguration.html
//
type CfnTemplatePropsMixin_TopicConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-topicconfiguration.html#cfn-quicksight-template-topicconfiguration-columngroupschemalist
	//
	ColumnGroupSchemaList interface{} `field:"optional" json:"columnGroupSchemaList" yaml:"columnGroupSchemaList"`
	// <p>Dataset schema.</p>.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-topicconfiguration.html#cfn-quicksight-template-topicconfiguration-datasetschema
	//
	DataSetSchema interface{} `field:"optional" json:"dataSetSchema" yaml:"dataSetSchema"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-topicconfiguration.html#cfn-quicksight-template-topicconfiguration-placeholder
	//
	Placeholder *string `field:"optional" json:"placeholder" yaml:"placeholder"`
}

