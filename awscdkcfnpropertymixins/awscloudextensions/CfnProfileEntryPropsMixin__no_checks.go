//go:build no_runtime_type_checking

package awscloudextensions

// Building without runtime type checking enabled, so all the below just return nil

func (c *jsiiProxy_CfnProfileEntryPropsMixin) validateApplyToParameters(construct constructs.IConstruct) error {
	return nil
}

func (c *jsiiProxy_CfnProfileEntryPropsMixin) validateSupportsParameters(construct constructs.IConstruct) error {
	return nil
}

func validateCfnProfileEntryPropsMixin_IsMixinParameters(x interface{}) error {
	return nil
}

func validateNewCfnProfileEntryPropsMixinParameters(props *CfnProfileEntryMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) error {
	return nil
}

