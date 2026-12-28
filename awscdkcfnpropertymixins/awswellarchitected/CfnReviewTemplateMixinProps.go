package awswellarchitected


// Properties for CfnReviewTemplatePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wellarchitected as wellarchitected } from '@aws-cdk/cfn-property-mixins';
//   const cfnReviewTemplateMixinProps: wellarchitected.CfnReviewTemplateMixinProps = {
//     description: 'description',
//     lenses: ['lenses'],
//     notes: 'notes',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     templateName: 'templateName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-reviewtemplate.html
//
type CfnReviewTemplateMixinProps struct {
	// The review template description.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-reviewtemplate.html#cfn-wellarchitected-reviewtemplate-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The lenses applied to the review template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-reviewtemplate.html#cfn-wellarchitected-reviewtemplate-lenses
	//
	Lenses *[]*string `field:"optional" json:"lenses" yaml:"lenses"`
	// The notes associated with the review template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-reviewtemplate.html#cfn-wellarchitected-reviewtemplate-notes
	//
	Notes *string `field:"optional" json:"notes" yaml:"notes"`
	// The tags assigned to the review template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-reviewtemplate.html#cfn-wellarchitected-reviewtemplate-tags
	//
	Tags *[]*CfnReviewTemplatePropsMixin_TagsItemsProperty `field:"optional" json:"tags" yaml:"tags"`
	// The name of the review template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wellarchitected-reviewtemplate.html#cfn-wellarchitected-reviewtemplate-templatename
	//
	TemplateName *string `field:"optional" json:"templateName" yaml:"templateName"`
}

