package awsscn


// The primary key field details.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const dataLakeDatasetPrimaryKeyFieldProperty: scn.CfnDatasetPropsMixin.DataLakeDatasetPrimaryKeyFieldProperty = {
//     name: 'name',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataset-datalakedatasetprimarykeyfield.html
//
type CfnDatasetPropsMixin_DataLakeDatasetPrimaryKeyFieldProperty struct {
	// The name of the primary key field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataset-datalakedatasetprimarykeyfield.html#cfn-scn-dataset-datalakedatasetprimarykeyfield-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
}

