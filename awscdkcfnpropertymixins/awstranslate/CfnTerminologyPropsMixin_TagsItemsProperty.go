package awstranslate


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_translate as translate } from '@aws-cdk/cfn-property-mixins';
//   const tagsItemsProperty: translate.CfnTerminologyPropsMixin.TagsItemsProperty = {
//     key: 'key',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-translate-terminology-tagsitems.html
//
type CfnTerminologyPropsMixin_TagsItemsProperty struct {
	// The key of the tag.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-translate-terminology-tagsitems.html#cfn-translate-terminology-tagsitems-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
	// The value of the tag.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-translate-terminology-tagsitems.html#cfn-translate-terminology-tagsitems-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

