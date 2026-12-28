package awsscn


// The partition field details.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const dataLakeDatasetPartitionFieldProperty: scn.CfnDatasetPropsMixin.DataLakeDatasetPartitionFieldProperty = {
//     name: 'name',
//     transform: {
//       type: 'type',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataset-datalakedatasetpartitionfield.html
//
type CfnDatasetPropsMixin_DataLakeDatasetPartitionFieldProperty struct {
	// The name of the partition field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataset-datalakedatasetpartitionfield.html#cfn-scn-dataset-datalakedatasetpartitionfield-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The transformation of the partition field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataset-datalakedatasetpartitionfield.html#cfn-scn-dataset-datalakedatasetpartitionfield-transform
	//
	Transform interface{} `field:"optional" json:"transform" yaml:"transform"`
}

