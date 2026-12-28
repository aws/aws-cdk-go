package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const columnSemanticTypeProperty: quicksight.CfnDataSetPropsMixin.ColumnSemanticTypeProperty = {
//     geographicalRole: 'geographicalRole',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-columnsemantictype.html
//
type CfnDataSetPropsMixin_ColumnSemanticTypeProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-columnsemantictype.html#cfn-quicksight-dataset-columnsemantictype-geographicalrole
	//
	GeographicalRole *string `field:"optional" json:"geographicalRole" yaml:"geographicalRole"`
}

